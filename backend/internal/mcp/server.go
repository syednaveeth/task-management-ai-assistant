package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/syed/task-assistant/backend/internal/model"
	"github.com/syed/task-assistant/backend/internal/repository"
)

// Server implements a minimal stdio JSON-RPC 2.0 MCP server exposing read-only task tools.
type Server struct {
	repo repository.TaskRepository
}

// NewServer constructs an MCP server backed by a TaskRepository.
func NewServer(repo repository.TaskRepository) *Server {
	return &Server{repo: repo}
}

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type callToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type toolCallResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ServeStdio reads newline-delimited JSON-RPC requests from in and writes responses to out.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		resp := s.HandleMessage(ctx, []byte(line))
		if resp == nil {
			continue // notification
		}
		encoded, err := json.Marshal(resp)
		if err != nil {
			return fmt.Errorf("marshal mcp response: %w", err)
		}
		if _, err := fmt.Fprintf(out, "%s\n", encoded); err != nil {
			return fmt.Errorf("write mcp response: %w", err)
		}
	}
	return scanner.Err()
}

// HandleMessage processes one JSON-RPC request and returns nil for notifications.
func (s *Server) HandleMessage(ctx context.Context, payload []byte) *jsonRPCResponse {
	var req jsonRPCRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			Error:   &jsonRPCError{Code: -32700, Message: "parse error"},
		}
	}

	// JSON-RPC notifications have no ID and expect no reply.
	if len(req.ID) == 0 || string(req.ID) == "null" {
		return nil
	}

	switch req.Method {
	case "initialize":
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "task-assistant-mcp",
					"version": "1.0.0",
				},
			},
		}

	case "tools/list":
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": listToolDefinitions(),
			},
		}

	case "tools/call":
		var params callToolParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &jsonRPCError{Code: -32602, Message: "invalid tools/call params"},
			}
		}
		res := s.executeTool(ctx, params)
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  res,
		}

	default:
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &jsonRPCError{Code: -32601, Message: "method not found"},
		}
	}
}

func (s *Server) executeTool(ctx context.Context, params callToolParams) toolCallResult {
	switch params.Name {
	case "searchTasks":
		var args struct {
			Search     string `json:"search"`
			Status     string `json:"status"`
			Priority   string `json:"priority"`
			AssignedTo string `json:"assigned_to"`
			Overdue    *bool  `json:"overdue"`
			PageSize   int    `json:"page_size"`
		}
		if len(params.Arguments) > 0 {
			if err := json.Unmarshal(params.Arguments, &args); err != nil {
				return errorToolResult("invalid searchTasks arguments: " + err.Error())
			}
		}
		filter := model.TaskFilter{
			Search:     args.Search,
			Status:     args.Status,
			Priority:   args.Priority,
			AssignedTo: args.AssignedTo,
			Overdue:    args.Overdue,
			Page:       1,
			PageSize:   args.PageSize,
		}
		if err := model.NormalizeAndValidateFilter(&filter); err != nil {
			return errorToolResult(err.Error())
		}
		res, err := s.repo.List(ctx, filter)
		if err != nil {
			return errorToolResult("failed to search tasks: " + err.Error())
		}
		return jsonToolResult(res)

	case "getTaskDetails":
		var args struct {
			TaskID string `json:"task_id"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return errorToolResult("invalid getTaskDetails arguments: " + err.Error())
		}
		id := strings.TrimSpace(args.TaskID)
		if !model.IsValidUUID(id) {
			return errorToolResult("task_id must be a valid UUID")
		}
		task, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return errorToolResult(err.Error())
		}
		return jsonToolResult(task)

	default:
		return errorToolResult("unknown tool: " + params.Name)
	}
}

func listToolDefinitions() []toolDefinition {
	return []toolDefinition{
		{
			Name:        "searchTasks",
			Description: "Search tasks from PostgreSQL using validated status, priority, assigned user, overdue flag, or keyword filters.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search":      map[string]any{"type": "string", "description": "Keyword matching task title or description"},
					"status":      map[string]any{"type": "string", "enum": []string{"Open", "In Progress", "Completed"}},
					"priority":    map[string]any{"type": "string", "enum": []string{"Low", "Medium", "High", "Critical"}},
					"assigned_to": map[string]any{"type": "string", "description": "Assignee name"},
					"overdue":     map[string]any{"type": "boolean", "description": "Filter overdue tasks"},
					"page_size":   map[string]any{"type": "integer", "minimum": 1, "maximum": 100},
				},
			},
		},
		{
			Name:        "getTaskDetails",
			Description: "Retrieve complete details of a single task by its UUID.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"task_id"},
				"properties": map[string]any{
					"task_id": map[string]any{"type": "string", "description": "Task UUID"},
				},
			},
		},
	}
}

func jsonToolResult(v any) toolCallResult {
	b, _ := json.MarshalIndent(v, "", "  ")
	return toolCallResult{
		Content: []toolContent{{Type: "text", Text: string(b)}},
	}
}

func errorToolResult(msg string) toolCallResult {
	return toolCallResult{
		Content: []toolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}
