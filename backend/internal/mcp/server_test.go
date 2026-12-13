package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/syed/task-assistant/backend/internal/model"
)

type stubMCPRepo struct {
	task model.Task
}

func (s *stubMCPRepo) Create(context.Context, model.CreateTaskInput) (model.Task, error) {
	return model.Task{}, nil
}
func (s *stubMCPRepo) GetByID(_ context.Context, id string) (model.Task, error) {
	if id != s.task.ID {
		return model.Task{}, model.ErrNotFound
	}
	return s.task, nil
}
func (s *stubMCPRepo) List(_ context.Context, _ model.TaskFilter) (model.TaskListResult, error) {
	return model.TaskListResult{Items: []model.Task{s.task}, Page: 1, PageSize: 10, TotalItems: 1, TotalPages: 1}, nil
}
func (s *stubMCPRepo) Update(context.Context, string, model.UpdateTaskInput) (model.Task, error) {
	return model.Task{}, nil
}
func (s *stubMCPRepo) UpdateStatus(context.Context, string, string) (model.Task, error) {
	return model.Task{}, nil
}
func (s *stubMCPRepo) UpdateAssignee(context.Context, string, string) (model.Task, error) {
	return model.Task{}, nil
}
func (s *stubMCPRepo) Delete(context.Context, string) error { return nil }
func (s *stubMCPRepo) GetDashboardStats(context.Context) (model.DashboardStats, error) {
	return model.DashboardStats{}, nil
}
func (s *stubMCPRepo) ExistsActiveDuplicate(context.Context, string, string, string) (bool, error) {
	return false, nil
}

func TestMCPServer_ToolsFlow(t *testing.T) {
	ctx := context.Background()
	taskID := "11111111-1111-1111-1111-111111111101"
	srv := NewServer(&stubMCPRepo{
		task: model.Task{ID: taskID, Title: "Improve API response time", Priority: "High", Status: "In Progress"},
	})

	// 1. tools/list
	listResp := srv.HandleMessage(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp.Error)
	}
	raw, _ := json.Marshal(listResp.Result)
	if !strings.Contains(string(raw), "searchTasks") || !strings.Contains(string(raw), "getTaskDetails") {
		t.Fatalf("expected searchTasks and getTaskDetails tools, got %s", raw)
	}

	// 2. tools/call searchTasks
	searchResp := srv.HandleMessage(ctx, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"searchTasks","arguments":{"priority":"High"}}}`))
	if searchResp.Error != nil {
		t.Fatalf("searchTasks failed: %+v", searchResp.Error)
	}

	// 3. tools/call getTaskDetails with invalid UUID reports tool error
	badResp := srv.HandleMessage(ctx, []byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"getTaskDetails","arguments":{"task_id":"not-a-uuid"}}}`))
	rawBad, _ := json.Marshal(badResp.Result)
	if !strings.Contains(string(rawBad), `"isError":true`) {
		t.Fatalf("expected isError=true for invalid UUID, got %s", rawBad)
	}
}
