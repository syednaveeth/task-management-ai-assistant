package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/syed/task-assistant/backend/internal/ai"
)

// AIServiceContract defines the AI service methods consumed by AIHandler.
type AIServiceContract interface {
	SuggestTask(ctx context.Context, req ai.SuggestRequest) (ai.SuggestResponse, error)
	SummarizeTask(ctx context.Context, taskID string) (ai.SummaryResponse, error)
	SearchTasks(ctx context.Context, query string) (ai.NLSearchResponse, error)
}

// AIHandler exposes REST endpoints for AI-assisted task workflows.
type AIHandler struct {
	service AIServiceContract
	logger  *slog.Logger
}

// NewAIHandler constructs an AIHandler.
func NewAIHandler(service AIServiceContract, logger *slog.Logger) *AIHandler {
	return &AIHandler{service: service, logger: logger}
}

// RegisterRoutes mounts AI workflow routes onto the given ServeMux.
func (h *AIHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/ai/suggest", h.Suggest)
	mux.HandleFunc("POST /api/tasks/{id}/ai-summary", h.Summary)
	mux.HandleFunc("POST /api/ai/search", h.Search)
}

func (h *AIHandler) Suggest(w http.ResponseWriter, r *http.Request) {
	var req ai.SuggestRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, h.logger, err)
		return
	}

	resp, err := h.service.SuggestTask(r.Context(), req)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *AIHandler) Summary(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	resp, err := h.service.SummarizeTask(r.Context(), id)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *AIHandler) Search(w http.ResponseWriter, r *http.Request) {
	var req ai.NLSearchRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, h.logger, err)
		return
	}

	resp, err := h.service.SearchTasks(r.Context(), req.Query)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}
