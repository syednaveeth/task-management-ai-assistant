package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/syed/task-assistant/backend/internal/model"
	"github.com/syed/task-assistant/backend/internal/repository"
)

// UserService handles assignable user listing and creation.
type UserService struct {
	repo repository.UserRepository
}

// NewUserService creates a UserService backed by UserRepository.
func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) ListUsers(ctx context.Context) ([]model.User, error) {
	return s.repo.List(ctx)
}

func (s *UserService) CreateUser(ctx context.Context, input model.CreateUserInput) (model.User, error) {
	if err := model.NormalizeAndValidateCreateUser(&input); err != nil {
		return model.User{}, err
	}

	if _, err := s.repo.GetByEmail(ctx, input.Email); err == nil {
		return model.User{}, fmt.Errorf("%w: a user with this email already exists", model.ErrConflict)
	} else if !errors.Is(err, model.ErrNotFound) {
		return model.User{}, err
	}

	return s.repo.Create(ctx, input)
}
