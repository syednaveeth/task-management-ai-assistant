package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/syed/task-assistant/backend/internal/model"
)

func fixedClock() time.Time {
	return time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

func TestTaskService_CreateTask(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)
	svc := NewTaskServiceWithClock(repo, fixedClock)

	created, err := svc.CreateTask(ctx, model.CreateTaskInput{
		Title:       "  Optimize dashboard query  ",
		Description: "Add composite index",
		AssignedTo:  "John",
		DueDate:     strPtr("2026-12-15"),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if created.Title != "Optimize dashboard query" {
		t.Fatalf("expected trimmed title, got %q", created.Title)
	}
	if created.Priority != model.PriorityMedium || created.Status != model.StatusOpen {
		t.Fatalf("expected default priority=Medium and status=Open, got %s/%s", created.Priority, created.Status)
	}

	// Duplicate active task with same title + assignee should return ErrConflict.
	_, err = svc.CreateTask(ctx, model.CreateTaskInput{
		Title:      "optimize dashboard query",
		AssignedTo: "john",
	})
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate task, got %v", err)
	}
}

func TestTaskService_CreateValidationErrors(t *testing.T) {
	ctx := context.Background()
	svc := NewTaskServiceWithClock(newMemoryTaskRepo(fixedClock), fixedClock)

	cases := []struct {
		name  string
		input model.CreateTaskInput
		field string
	}{
		{
			name:  "missing title",
			input: model.CreateTaskInput{Title: "   ", Priority: model.PriorityHigh},
			field: "title",
		},
		{
			name:  "invalid priority",
			input: model.CreateTaskInput{Title: "Valid", Priority: "Urgent"},
			field: "priority",
		},
		{
			name:  "invalid status",
			input: model.CreateTaskInput{Title: "Valid", Status: "Archived"},
			field: "status",
		},
		{
			name:  "invalid due_date format",
			input: model.CreateTaskInput{Title: "Valid", DueDate: strPtr("2026-02-30")},
			field: "due_date",
		},
		{
			name:  "past due_date on creation",
			input: model.CreateTaskInput{Title: "Valid", DueDate: strPtr("2026-12-11")},
			field: "due_date",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateTask(ctx, tc.input)
			var valErr *model.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("expected ValidationError, got %v", err)
			}
			if _, ok := valErr.Details[tc.field]; !ok {
				t.Fatalf("expected detail for %q, got %+v", tc.field, valErr.Details)
			}
		})
	}
}

func TestTaskService_UpdateAndDelete(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)
	svc := NewTaskServiceWithClock(repo, fixedClock)

	created, err := svc.CreateTask(ctx, model.CreateTaskInput{
		Title:      "Setup CI pipeline",
		AssignedTo: "Alex",
		Priority:   model.PriorityHigh,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	updated, err := svc.UpdateTask(ctx, created.ID, model.UpdateTaskInput{
		Title:       "Setup CI/CD pipeline",
		Description: "Include test stage",
		AssignedTo:  "Priya",
		Priority:    model.PriorityCritical,
		Status:      model.StatusInProgress,
		DueDate:     strPtr("2026-12-10"), // updating allows pre-existing or adjusted dates
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Priority != model.PriorityCritical || updated.AssignedTo != "Priya" {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}

	statusUpdated, err := svc.UpdateTaskStatus(ctx, created.ID, model.StatusCompleted)
	if err != nil || statusUpdated.Status != model.StatusCompleted {
		t.Fatalf("status update failed: %v, status=%s", err, statusUpdated.Status)
	}

	if err := svc.DeleteTask(ctx, created.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := svc.GetTask(ctx, created.ID); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestTaskService_SearchFilterAndDashboard(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)
	svc := NewTaskServiceWithClock(repo, fixedClock)

	_, _ = repo.Create(ctx, model.CreateTaskInput{
		Title:       "Improve API latency",
		Description: "Dashboard takes 10 seconds",
		AssignedTo:  "John",
		Priority:    model.PriorityHigh,
		Status:      model.StatusInProgress,
		DueDate:     strPtr("2026-12-10"), // overdue
	})
	_, _ = repo.Create(ctx, model.CreateTaskInput{
		Title:       "Write user guide",
		Description: "Update onboarding docs",
		AssignedTo:  "Priya",
		Priority:    model.PriorityLow,
		Status:      model.StatusCompleted,
		DueDate:     strPtr("2026-12-09"),
	})
	_, _ = repo.Create(ctx, model.CreateTaskInput{
		Title:       "Rotate JWT secret",
		Description: "Security compliance",
		AssignedTo:  "John",
		Priority:    model.PriorityCritical,
		Status:      model.StatusOpen,
		DueDate:     strPtr("2026-12-20"),
	})

	// Search by keyword
	res, err := svc.ListTasks(ctx, model.TaskFilter{Search: "10 seconds"})
	if err != nil || res.TotalItems != 1 {
		t.Fatalf("expected 1 keyword match, got %d (err=%v)", res.TotalItems, err)
	}

	// Filter by overdue + assignee
	res, err = svc.ListTasks(ctx, model.TaskFilter{AssignedTo: "John", Overdue: boolPtr(true)})
	if err != nil || res.TotalItems != 1 || res.Items[0].Title != "Improve API latency" {
		t.Fatalf("expected 1 overdue John task, got %+v (err=%v)", res, err)
	}

	// Urgency sort should put Critical Open task before Completed task
	res, err = svc.ListTasks(ctx, model.TaskFilter{SortBy: model.SortByUrgency, Page: 1, PageSize: 2})
	if err != nil || len(res.Items) != 2 || res.Items[0].Priority != model.PriorityCritical {
		t.Fatalf("unexpected urgency sort result: %+v (err=%v)", res.Items, err)
	}

	// Dashboard stats
	stats, err := svc.GetDashboard(ctx)
	if err != nil {
		t.Fatalf("dashboard failed: %v", err)
	}
	if stats.TotalTasks != 3 || stats.OverdueTasks != 1 || stats.ByPriority[model.PriorityCritical] != 1 {
		t.Fatalf("unexpected dashboard stats: %+v", stats)
	}
}
