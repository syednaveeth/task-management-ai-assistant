package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/syed/task-assistant/backend/internal/model"
)

// TaskServiceContract defines the service methods consumed by TaskHandler.
type TaskServiceContract interface {
	CreateTask(ctx context.Context, input model.CreateTaskInput) (model.Task, error)
	GetTask(ctx context.Context, id string) (model.Task, error)
	ListTasks(ctx context.Context, filter model.TaskFilter) (model.TaskListResult, error)
	UpdateTask(ctx context.Context, id string, input model.UpdateTaskInput) (model.Task, error)
	UpdateTaskStatus(ctx context.Context, id string, status string) (model.Task, error)
	AssignTask(ctx context.Context, id string, assignedTo string) (model.Task, error)
	DeleteTask(ctx context.Context, id string) error
	GetDashboard(ctx context.Context) (model.DashboardStats, error)
}

// TaskHandler handles HTTP requests for tasks and dashboard metrics.
type TaskHandler struct {
	service TaskServiceContract
	logger  *slog.Logger
}

// NewTaskHandler constructs a TaskHandler.
func NewTaskHandler(service TaskServiceContract, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{service: service, logger: logger}
}

// RegisterRoutes mounts all core task and dashboard routes on the given ServeMux.
func (h *TaskHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/dashboard", h.GetDashboard)
	mux.HandleFunc("GET /api/tasks", h.ListTasks)
	mux.HandleFunc("POST /api/tasks", h.CreateTask)
	mux.HandleFunc("GET /api/tasks/{id}", h.GetTask)
	mux.HandleFunc("PUT /api/tasks/{id}", h.UpdateTask)
	mux.HandleFunc("PATCH /api/tasks/{id}/status", h.UpdateTaskStatus)
	mux.HandleFunc("PATCH /api/tasks/{id}/assign", h.AssignTask)
	mux.HandleFunc("DELETE /api/tasks/{id}", h.DeleteTask)
}

func (h *TaskHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetDashboard(r.Context())
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, stats)
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := model.TaskFilter{
		Search:     q.Get("search"),
		Status:     q.Get("status"),
		Priority:   q.Get("priority"),
		AssignedTo: q.Get("assigned_to"),
		SortBy:     q.Get("sort_by"),
		SortOrder:  q.Get("sort_order"),
	}

	if rawOverdue := strings.TrimSpace(q.Get("overdue")); rawOverdue != "" {
		b, err := strconv.ParseBool(rawOverdue)
		if err != nil {
			WriteError(w, h.logger, &model.ValidationError{
				Message: "Invalid query parameter",
				Details: map[string]string{"overdue": "overdue must be true or false"},
			})
			return
		}
		filter.Overdue = &b
	}

	if rawPage := strings.TrimSpace(q.Get("page")); rawPage != "" {
		page, err := strconv.Atoi(rawPage)
		if err != nil || page < 1 {
			WriteError(w, h.logger, &model.ValidationError{
				Message: "Invalid query parameter",
				Details: map[string]string{"page": "page must be a positive integer"},
			})
			return
		}
		filter.Page = page
	}

	if rawPageSize := strings.TrimSpace(q.Get("page_size")); rawPageSize != "" {
		ps, err := strconv.Atoi(rawPageSize)
		if err != nil || ps < 1 {
			WriteError(w, h.logger, &model.ValidationError{
				Message: "Invalid query parameter",
				Details: map[string]string{"page_size": "page_size must be a positive integer"},
			})
			return
		}
		filter.PageSize = ps
	}

	result, err := h.service.ListTasks(r.Context(), filter)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, result)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input model.CreateTaskInput
	if err := DecodeJSON(w, r, &input); err != nil {
		WriteError(w, h.logger, err)
		return
	}
	task, err := h.service.CreateTask(r.Context(), input)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	task, err := h.service.GetTask(r.Context(), id)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var input model.UpdateTaskInput
	if err := DecodeJSON(w, r, &input); err != nil {
		WriteError(w, h.logger, err)
		return
	}
	task, err := h.service.UpdateTask(r.Context(), id, input)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) UpdateTaskStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var input model.UpdateStatusInput
	if err := DecodeJSON(w, r, &input); err != nil {
		WriteError(w, h.logger, err)
		return
	}
	task, err := h.service.UpdateTaskStatus(r.Context(), id, input.Status)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) AssignTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var input model.AssignTaskInput
	if err := DecodeJSON(w, r, &input); err != nil {
		WriteError(w, h.logger, err)
		return
	}
	task, err := h.service.AssignTask(r.Context(), id, input.AssignedTo)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.DeleteTask(r.Context(), id); err != nil {
		WriteError(w, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
