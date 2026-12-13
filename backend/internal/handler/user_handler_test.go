package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/syed/task-assistant/backend/internal/model"
)

type mockUserService struct {
	users []model.User
}

func (m *mockUserService) ListUsers(_ context.Context) ([]model.User, error) {
	return m.users, nil
}

func (m *mockUserService) CreateUser(_ context.Context, input model.CreateUserInput) (model.User, error) {
	if err := model.NormalizeAndValidateCreateUser(&input); err != nil {
		return model.User{}, err
	}
	u := model.User{
		ID:    "22222222-2222-2222-2222-222222222210",
		Name:  input.Name,
		Email: input.Email,
		Role:  input.Role,
	}
	m.users = append(m.users, u)
	return u, nil
}

func TestUserHandler_ListAndCreate(t *testing.T) {
	mux := http.NewServeMux()
	svc := &mockUserService{
		users: []model.User{{ID: "22222222-2222-2222-2222-222222222201", Name: "John", Role: "Engineer"}},
	}
	NewUserHandler(svc, slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	body, _ := json.Marshal(map[string]string{"name": "Syed", "email": "syed@sourcetrace.com", "role": "Lead"})
	req = httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}
