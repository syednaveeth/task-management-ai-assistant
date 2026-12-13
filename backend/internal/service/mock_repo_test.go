package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/syed/task-assistant/backend/internal/model"
)

type memoryTaskRepo struct {
	tasks map[string]model.Task
	seq   int
	now   func() time.Time
}

func newMemoryTaskRepo(now func() time.Time) *memoryTaskRepo {
	return &memoryTaskRepo{
		tasks: make(map[string]model.Task),
		now:   now,
	}
}

func (m *memoryTaskRepo) Create(_ context.Context, input model.CreateTaskInput) (model.Task, error) {
	m.seq++
	id := fmt.Sprintf("11111111-1111-1111-1111-%012d", m.seq)
	ts := m.now().UTC()
	task := model.Task{
		ID:          id,
		Title:       input.Title,
		Description: input.Description,
		AssignedTo:  input.AssignedTo,
		Priority:    input.Priority,
		Status:      input.Status,
		DueDate:     input.DueDate,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}
	m.tasks[id] = task
	return task, nil
}

func (m *memoryTaskRepo) GetByID(_ context.Context, id string) (model.Task, error) {
	task, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	return task, nil
}

func (m *memoryTaskRepo) List(_ context.Context, filter model.TaskFilter) (model.TaskListResult, error) {
	today := m.now().UTC().Format("2006-01-02")
	matched := make([]model.Task, 0)

	for _, t := range m.tasks {
		if filter.Search != "" {
			q := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(t.Title), q) && !strings.Contains(strings.ToLower(t.Description), q) {
				continue
			}
		}
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Priority != "" && t.Priority != filter.Priority {
			continue
		}
		if filter.AssignedTo != "" && !strings.Contains(strings.ToLower(t.AssignedTo), strings.ToLower(filter.AssignedTo)) {
			continue
		}
		if filter.Overdue != nil {
			isOverdue := t.DueDate != nil && *t.DueDate < today && t.Status != model.StatusCompleted
			if *filter.Overdue != isOverdue {
				continue
			}
		}
		matched = append(matched, t)
	}

	sort.Slice(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		switch filter.SortBy {
		case model.SortByUrgency:
			aDone, bDone := a.Status == model.StatusCompleted, b.Status == model.StatusCompleted
			if aDone != bDone {
				return !aDone
			}
			pa, pb := priorityRank(a.Priority), priorityRank(b.Priority)
			if pa != pb {
				return pa < pb
			}
			return compareDueDates(a.DueDate, b.DueDate, true)
		case model.SortByDueDate:
			return compareDueDates(a.DueDate, b.DueDate, filter.SortOrder == model.SortOrderAsc)
		default:
			if filter.SortOrder == model.SortOrderAsc {
				return a.CreatedAt.Before(b.CreatedAt)
			}
			return a.CreatedAt.After(b.CreatedAt)
		}
	})

	total := len(matched)
	start := (filter.Page - 1) * filter.PageSize
	if start >= total {
		return model.TaskListResult{
			Items:      []model.Task{},
			Page:       filter.Page,
			PageSize:   filter.PageSize,
			TotalItems: total,
			TotalPages: calcPages(total, filter.PageSize),
		}, nil
	}
	end := start + filter.PageSize
	if end > total {
		end = total
	}
	return model.TaskListResult{
		Items:      matched[start:end],
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalItems: total,
		TotalPages: calcPages(total, filter.PageSize),
	}, nil
}

func (m *memoryTaskRepo) Update(_ context.Context, id string, input model.UpdateTaskInput) (model.Task, error) {
	task, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	task.Title = input.Title
	task.Description = input.Description
	task.AssignedTo = input.AssignedTo
	task.Priority = input.Priority
	task.Status = input.Status
	task.DueDate = input.DueDate
	task.UpdatedAt = m.now().UTC()
	m.tasks[id] = task
	return task, nil
}

func (m *memoryTaskRepo) UpdateStatus(_ context.Context, id string, status string) (model.Task, error) {
	task, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	task.Status = status
	task.UpdatedAt = m.now().UTC()
	m.tasks[id] = task
	return task, nil
}

func (m *memoryTaskRepo) UpdateAssignee(_ context.Context, id string, assignedTo string) (model.Task, error) {
	task, ok := m.tasks[id]
	if !ok {
		return model.Task{}, model.ErrNotFound
	}
	task.AssignedTo = assignedTo
	task.UpdatedAt = m.now().UTC()
	m.tasks[id] = task
	return task, nil
}

func (m *memoryTaskRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return model.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}

func (m *memoryTaskRepo) GetDashboardStats(_ context.Context) (model.DashboardStats, error) {
	today := m.now().UTC().Format("2006-01-02")
	stats := model.DashboardStats{
		ByPriority: map[string]int{
			model.PriorityLow:      0,
			model.PriorityMedium:   0,
			model.PriorityHigh:     0,
			model.PriorityCritical: 0,
		},
	}
	for _, t := range m.tasks {
		stats.TotalTasks++
		switch t.Status {
		case model.StatusOpen:
			stats.OpenTasks++
		case model.StatusInProgress:
			stats.InProgressTasks++
		case model.StatusCompleted:
			stats.CompletedTasks++
		}
		if t.DueDate != nil && *t.DueDate < today && t.Status != model.StatusCompleted {
			stats.OverdueTasks++
		}
		stats.ByPriority[t.Priority]++
	}
	return stats, nil
}

func (m *memoryTaskRepo) ExistsActiveDuplicate(_ context.Context, title, assignedTo, excludeID string) (bool, error) {
	tNorm := strings.ToLower(strings.TrimSpace(title))
	aNorm := strings.ToLower(strings.TrimSpace(assignedTo))
	for id, task := range m.tasks {
		if excludeID != "" && id == excludeID {
			continue
		}
		if task.Status == model.StatusCompleted {
			continue
		}
		if strings.ToLower(strings.TrimSpace(task.Title)) == tNorm &&
			strings.ToLower(strings.TrimSpace(task.AssignedTo)) == aNorm {
			return true, nil
		}
	}
	return false, nil
}

func priorityRank(p string) int {
	switch p {
	case model.PriorityCritical:
		return 1
	case model.PriorityHigh:
		return 2
	case model.PriorityMedium:
		return 3
	default:
		return 4
	}
}

func compareDueDates(a, b *string, asc bool) bool {
	if a == nil && b == nil {
		return false
	}
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	if asc {
		return *a < *b
	}
	return *a > *b
}

func calcPages(total, size int) int {
	if total == 0 {
		return 0
	}
	return (total + size - 1) / size
}
