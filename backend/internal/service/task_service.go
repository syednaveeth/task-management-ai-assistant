package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/syed/task-assistant/backend/internal/model"
	"github.com/syed/task-assistant/backend/internal/repository"
)

// TaskService handles core task management business logic independently of AI.
type TaskService struct {
	repo repository.TaskRepository
	now  func() time.Time
}

// NewTaskService creates a TaskService with the given repository.
func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
		now:  time.Now,
	}
}

// NewTaskServiceWithClock creates a TaskService with an injectable clock for deterministic tests.
func NewTaskServiceWithClock(repo repository.TaskRepository, now func() time.Time) *TaskService {
	return &TaskService{
		repo: repo,
		now:  now,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, input model.CreateTaskInput) (model.Task, error) {
	if err := model.NormalizeAndValidateCreate(&input, s.now()); err != nil {
		return model.Task{}, err
	}

	if input.Status != model.StatusCompleted {
		dup, err := s.repo.ExistsActiveDuplicate(ctx, input.Title, input.AssignedTo, "")
		if err != nil {
			return model.Task{}, err
		}
		if dup {
			return model.Task{}, fmt.Errorf("%w: an active task with the same title and assignee already exists", model.ErrConflict)
		}
	}

	return s.repo.Create(ctx, input)
}

func (s *TaskService) GetTask(ctx context.Context, id string) (model.Task, error) {
	if !model.IsValidUUID(id) {
		return model.Task{}, fmt.Errorf("%w: invalid task id format", model.ErrBadRequest)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *TaskService) ListTasks(ctx context.Context, filter model.TaskFilter) (model.TaskListResult, error) {
	if err := model.NormalizeAndValidateFilter(&filter); err != nil {
		return model.TaskListResult{}, err
	}
	return s.repo.List(ctx, filter)
}

func (s *TaskService) UpdateTask(ctx context.Context, id string, input model.UpdateTaskInput) (model.Task, error) {
	if !model.IsValidUUID(id) {
		return model.Task{}, fmt.Errorf("%w: invalid task id format", model.ErrBadRequest)
	}
	if err := model.NormalizeAndValidateUpdate(&input); err != nil {
		return model.Task{}, err
	}

	if input.Status != model.StatusCompleted {
		dup, err := s.repo.ExistsActiveDuplicate(ctx, input.Title, input.AssignedTo, id)
		if err != nil {
			return model.Task{}, err
		}
		if dup {
			return model.Task{}, fmt.Errorf("%w: another active task with the same title and assignee already exists", model.ErrConflict)
		}
	}

	return s.repo.Update(ctx, id, input)
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, id string, status string) (model.Task, error) {
	if !model.IsValidUUID(id) {
		return model.Task{}, fmt.Errorf("%w: invalid task id format", model.ErrBadRequest)
	}
	status = strings.TrimSpace(status)
	if !model.IsValidStatus(status) {
		return model.Task{}, &model.ValidationError{
			Message: "Invalid task status",
			Details: map[string]string{"status": "status must be Open, In Progress, or Completed"},
		}
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *TaskService) AssignTask(ctx context.Context, id string, assignedTo string) (model.Task, error) {
	if !model.IsValidUUID(id) {
		return model.Task{}, fmt.Errorf("%w: invalid task id format", model.ErrBadRequest)
	}
	assignedTo = strings.TrimSpace(assignedTo)
	if len([]rune(assignedTo)) > model.MaxAssigneeLength {
		return model.Task{}, &model.ValidationError{
			Message: "Invalid assignee",
			Details: map[string]string{"assigned_to": fmt.Sprintf("assigned_to must not exceed %d characters", model.MaxAssigneeLength)},
		}
	}
	return s.repo.UpdateAssignee(ctx, id, assignedTo)
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	if !model.IsValidUUID(id) {
		return fmt.Errorf("%w: invalid task id format", model.ErrBadRequest)
	}
	return s.repo.Delete(ctx, id)
}

func (s *TaskService) GetDashboard(ctx context.Context) (model.DashboardStats, error) {
	return s.repo.GetDashboardStats(ctx)
}
