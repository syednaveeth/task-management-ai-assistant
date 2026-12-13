package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/syed/task-assistant/backend/internal/ai"
	"github.com/syed/task-assistant/backend/internal/model"
)

type mockTaskService struct {
	tasks map[string]model.Task
}

func (m *mockTaskService) CreateTask(_ context.Context, input model.CreateTaskInput) (model.Task, error) {
	if err := model.NormalizeAndValidateCreate(&input, time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)); err != nil {
		return model.Task{}, err
	}
	task := model.Task{
		ID:          "11111111-1111-1111-1111-111111111101",
		Title:       input.Title,
		Description: input.Description,
		AssignedTo:  input.AssignedTo,
		Priority:    input.Priority,
		Status:      input.Status,
		DueDate:     input.DueDate,
	}
	m.tasks[task.ID] = task
	return task, nil
}

func (m *mockTaskService) GetTask(_ context.Context, id string) (model.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	return t, nil
}

func (m *mockTaskService) ListTasks(_ context.Context, filter model.TaskFilter) (model.TaskListResult, error) {
	if err := model.NormalizeAndValidateFilter(&filter); err != nil {
		return model.TaskListResult{}, err
	}
	items := make([]model.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		items = append(items, t)
	}
	return model.TaskListResult{Items: items, Page: filter.Page, PageSize: filter.PageSize, TotalItems: len(items), TotalPages: 1}, nil
}

func (m *mockTaskService) UpdateTask(_ context.Context, id string, input model.UpdateTaskInput) (model.Task, error) {
	if _, ok := m.tasks[id]; !ok {
		return model.Task{}, model.ErrNotFound
	}
	if err := model.NormalizeAndValidateUpdate(&input); err != nil {
		return model.Task{}, err
	}
	t := model.Task{ID: id, Title: input.Title, Priority: input.Priority, Status: input.Status}
	m.tasks[id] = t
	return t, nil
}

func (m *mockTaskService) UpdateTaskStatus(_ context.Context, id, status string) (model.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	t.Status = status
	m.tasks[id] = t
	return t, nil
}

func (m *mockTaskService) AssignTask(_ context.Context, id, assignedTo string) (model.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	t.AssignedTo = assignedTo
	m.tasks[id] = t
	return t, nil
}

func (m *mockTaskService) DeleteTask(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return model.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}

func (m *mockTaskService) GetDashboard(_ context.Context) (model.DashboardStats, error) {
	return model.DashboardStats{TotalTasks: len(m.tasks), ByPriority: map[string]int{"High": 1}}, nil
}

type mockAIService struct{}

func (m *mockAIService) SuggestTask(_ context.Context, req ai.SuggestRequest) (ai.SuggestResponse, error) {
	if req.Title == "" {
		return ai.SuggestResponse{}, &model.ValidationError{Message: "title required", Details: map[string]string{"title": "required"}}
	}
	return ai.SuggestResponse{Category: "Performance", Priority: "High", Complexity: "Medium"}, nil
}

func (m *mockAIService) SummarizeTask(_ context.Context, taskID string) (ai.SummaryResponse, error) {
	if !model.IsValidUUID(taskID) {
		return ai.SummaryResponse{}, model.ErrBadRequest
	}
	return ai.SummaryResponse{TaskID: taskID, WhatNeedsToBeDone: "Fix latency"}, nil
}

func (m *mockAIService) SearchTasks(_ context.Context, query string) (ai.NLSearchResponse, error) {
	return ai.NLSearchResponse{Query: query, Items: []model.Task{}, TotalItems: 0}, nil
}

func setupTestServer() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	taskSvc := &mockTaskService{tasks: make(map[string]model.Task)}
	NewTaskHandler(taskSvc, logger).RegisterRoutes(mux)
	NewAIHandler(&mockAIService{}, logger).RegisterRoutes(mux)
	mux.HandleFunc("GET /api/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})
	return WithMiddleware(mux, "http://localhost:5173", logger)
}

func TestHandlers_TaskAndAIWorkflows(t *testing.T) {
	srv := setupTestServer()

	// Unknown JSON field must fail with 400 BAD_REQUEST.
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"Test","unknown":1}`))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown field, got %d", rec.Code)
	}

	// Empty title must return 422 VALIDATION_ERROR.
	req = httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":""}`))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for blank title, got %d", rec.Code)
	}

	// Valid task creation returns 201.
	req = httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"Optimize query","priority":"High"}`))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid create, got %d (%s)", rec.Code, rec.Body.String())
	}

	// AI suggest returns 200.
	req = httptest.NewRequest(http.MethodPost, "/api/ai/suggest", bytes.NewBufferString(`{"title":"Slow dashboard","description":"Takes 10s"}`))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from AI suggest, got %d", rec.Code)
	}
	var suggestResp ai.SuggestResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &suggestResp)
	if suggestResp.Priority != "High" {
		t.Fatalf("expected High priority suggestion, got %+v", suggestResp)
	}

	// Missing task returns 404.
	req = httptest.NewRequest(http.MethodGet, "/api/tasks/99999999-9999-9999-9999-999999999999", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	// Panic recovery returns 500 JSON error.
	req = httptest.NewRequest(http.MethodGet, "/api/panic", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on panic, got %d", rec.Code)
	}
}
