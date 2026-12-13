package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/syed/task-assistant/backend/internal/model"
)

type memoryUserRepo struct {
	users map[string]model.User
	seq   int
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{users: make(map[string]model.User)}
}

func (m *memoryUserRepo) List(_ context.Context) ([]model.User, error) {
	items := make([]model.User, 0, len(m.users))
	for _, u := range m.users {
		items = append(items, u)
	}
	return items, nil
}

func (m *memoryUserRepo) GetByID(_ context.Context, id string) (model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return model.User{}, model.ErrNotFound
	}
	return u, nil
}

func (m *memoryUserRepo) GetByName(_ context.Context, name string) (model.User, error) {
	target := strings.ToLower(strings.TrimSpace(name))
	for _, u := range m.users {
		if strings.ToLower(strings.TrimSpace(u.Name)) == target {
			return u, nil
		}
	}
	return model.User{}, model.ErrNotFound
}

func (m *memoryUserRepo) GetByEmail(_ context.Context, email string) (model.User, error) {
	target := strings.ToLower(strings.TrimSpace(email))
	for _, u := range m.users {
		if strings.ToLower(strings.TrimSpace(u.Email)) == target {
			return u, nil
		}
	}
	return model.User{}, model.ErrNotFound
}

func (m *memoryUserRepo) Create(_ context.Context, input model.CreateUserInput) (model.User, error) {
	m.seq++
	id := "22222222-2222-2222-2222-00000000000" + string(rune('0'+m.seq))
	ts := time.Now().UTC()
	u := model.User{
		ID:        id,
		Name:      input.Name,
		Email:     input.Email,
		Role:      input.Role,
		CreatedAt: ts,
		UpdatedAt: ts,
	}
	m.users[id] = u
	return u, nil
}

func TestUserService_CreateAndList(t *testing.T) {
	ctx := context.Background()
	svc := NewUserService(newMemoryUserRepo())

	created, err := svc.CreateUser(ctx, model.CreateUserInput{
		Name:  "Syed",
		Email: "syed@sourcetrace.com",
	})
	if err != nil {
		t.Fatalf("expected user creation to succeed, got %v", err)
	}
	if created.Role != "Member" {
		t.Fatalf("expected default role Member, got %q", created.Role)
	}

	_, err = svc.CreateUser(ctx, model.CreateUserInput{
		Name:  "Syed Duplicate",
		Email: "  SYED@sourcetrace.com  ",
	})
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate email, got %v", err)
	}

	_, err = svc.CreateUser(ctx, model.CreateUserInput{Name: "Alex"})
	var valErr *model.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for missing email, got %v", err)
	}

	users, err := svc.ListUsers(ctx)
	if err != nil || len(users) != 1 {
		t.Fatalf("expected 1 user, got len=%d err=%v", len(users), err)
	}
}
