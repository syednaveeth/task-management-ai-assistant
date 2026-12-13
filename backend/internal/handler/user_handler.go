package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/syed/task-assistant/backend/internal/model"
)

// UserServicePort defines user operations required by HTTP handlers.
type UserServicePort interface {
	ListUsers(ctx context.Context) ([]model.User, error)
	CreateUser(ctx context.Context, input model.CreateUserInput) (model.User, error)
}

// UserHandler exposes REST endpoints for assignable users.
type UserHandler struct {
	service UserServicePort
	logger  *slog.Logger
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(service UserServicePort, logger *slog.Logger) *UserHandler {
	return &UserHandler{service: service, logger: logger}
}

// RegisterRoutes attaches user routes to the HTTP mux.
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/users", h.ListUsers)
	mux.HandleFunc("POST /api/users", h.CreateUser)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.ListUsers(r.Context())
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": users})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input model.CreateUserInput
	if err := DecodeJSON(w, r, &input); err != nil {
		WriteError(w, h.logger, err)
		return
	}
	user, err := h.service.CreateUser(r.Context(), input)
	if err != nil {
		WriteError(w, h.logger, err)
		return
	}
	WriteJSON(w, http.StatusCreated, user)
}
