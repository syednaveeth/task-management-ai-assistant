package model

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Priority values allowed for a task.
const (
	PriorityLow      = "Low"
	PriorityMedium   = "Medium"
	PriorityHigh     = "High"
	PriorityCritical = "Critical"
)

// Status values allowed for a task.
const (
	StatusOpen       = "Open"
	StatusInProgress = "In Progress"
	StatusCompleted  = "Completed"
)

// Sort fields allowed when listing tasks.
const (
	SortByCreatedAt = "created_at"
	SortByDueDate   = "due_date"
	SortByUrgency   = "urgency"
)

// Sort orders allowed when listing tasks.
const (
	SortOrderAsc  = "asc"
	SortOrderDesc = "desc"
)

const (
	MaxTitleLength       = 200
	MaxDescriptionLength = 5000
	MaxAssigneeLength    = 100
	DefaultPageSize      = 10
	MaxPageSize          = 100
)

var (
	ErrNotFound   = errors.New("resource not found")
	ErrConflict   = errors.New("resource conflict")
	ErrBadRequest = errors.New("bad request")
)

// ValidationError carries field-level validation failures mapped to HTTP 422.
type ValidationError struct {
	Message string
	Details map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Task represents the canonical task domain entity stored in PostgreSQL.
type Task struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	AssignedUserID *string   `json:"assigned_user_id"`
	AssignedTo     string    `json:"assigned_to"`
	Priority       string    `json:"priority"`
	Status         string    `json:"status"`
	DueDate        *string   `json:"due_date"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CreateTaskInput holds validated fields for creating a new task.
type CreateTaskInput struct {
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	AssignedUserID *string `json:"assigned_user_id"`
	AssignedTo     string  `json:"assigned_to"`
	Priority       string  `json:"priority"`
	Status         string  `json:"status"`
	DueDate        *string `json:"due_date"`
}

// UpdateTaskInput holds validated fields for updating an existing task.
type UpdateTaskInput struct {
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	AssignedUserID *string `json:"assigned_user_id"`
	AssignedTo     string  `json:"assigned_to"`
	Priority       string  `json:"priority"`
	Status         string  `json:"status"`
	DueDate        *string `json:"due_date"`
}

// UpdateStatusInput holds a status transition payload.
type UpdateStatusInput struct {
	Status string `json:"status"`
}

// AssignTaskInput holds a task assignment payload.
type AssignTaskInput struct {
	AssignedUserID *string `json:"assigned_user_id"`
	AssignedTo     string  `json:"assigned_to"`
}

// TaskFilter holds strictly validated query/search parameters.
type TaskFilter struct {
	Search     string `json:"search,omitempty"`
	Status     string `json:"status,omitempty"`
	Priority   string `json:"priority,omitempty"`
	AssignedTo string `json:"assigned_to,omitempty"`
	Overdue    *bool  `json:"overdue,omitempty"`
	SortBy     string `json:"sort_by"`
	SortOrder  string `json:"sort_order"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

// TaskListResult represents a paginated list of tasks.
type TaskListResult struct {
	Items      []Task `json:"items"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalItems int    `json:"total_items"`
	TotalPages int    `json:"total_pages"`
}

// DashboardStats represents live task aggregations calculated in PostgreSQL.
type DashboardStats struct {
	TotalTasks      int            `json:"total_tasks"`
	OpenTasks       int            `json:"open_tasks"`
	InProgressTasks int            `json:"in_progress_tasks"`
	CompletedTasks  int            `json:"completed_tasks"`
	OverdueTasks    int            `json:"overdue_tasks"`
	ByPriority      map[string]int `json:"by_priority"`
}

// IsValidPriority checks whether p is one of the allowed priority levels.
func IsValidPriority(p string) bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityCritical:
		return true
	default:
		return false
	}
}

// IsValidStatus checks whether s is one of the allowed task statuses.
func IsValidStatus(s string) bool {
	switch s {
	case StatusOpen, StatusInProgress, StatusCompleted:
		return true
	default:
		return false
	}
}

// IsValidUUID checks canonical 36-character UUID syntax.
func IsValidUUID(id string) bool {
	if len(id) != 36 {
		return false
	}
	if id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
		return false
	}
	clean := strings.ReplaceAll(id, "-", "")
	if len(clean) != 32 {
		return false
	}
	_, err := hex.DecodeString(clean)
	return err == nil
}

// NormalizeAndValidateCreate validates and normalizes a task creation payload.
func NormalizeAndValidateCreate(in *CreateTaskInput, today time.Time) error {
	details := make(map[string]string)

	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.AssignedTo = strings.TrimSpace(in.AssignedTo)
	in.AssignedUserID = normalizeOptionalID(in.AssignedUserID)
	in.Priority = strings.TrimSpace(in.Priority)
	in.Status = strings.TrimSpace(in.Status)

	if in.Priority == "" {
		in.Priority = PriorityMedium
	}
	if in.Status == "" {
		in.Status = StatusOpen
	}

	if in.AssignedUserID != nil && !IsValidUUID(*in.AssignedUserID) {
		details["assigned_user_id"] = "assigned_user_id must be a valid UUID"
	}
	validateCommonTaskFields(in.Title, in.Description, in.AssignedTo, in.Priority, in.Status, details)

	normalizedDue, errMsg := normalizeDueDate(in.DueDate)
	if errMsg != "" {
		details["due_date"] = errMsg
	} else if normalizedDue != nil {
		todayStr := today.UTC().Format("2006-01-02")
		if *normalizedDue < todayStr {
			details["due_date"] = "due_date cannot be in the past when creating a task"
		}
		in.DueDate = normalizedDue
	} else {
		in.DueDate = nil
	}

	if len(details) > 0 {
		return &ValidationError{Message: "Invalid task input", Details: details}
	}
	return nil
}

// NormalizeAndValidateUpdate validates and normalizes a task update payload.
func NormalizeAndValidateUpdate(in *UpdateTaskInput) error {
	details := make(map[string]string)

	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.AssignedTo = strings.TrimSpace(in.AssignedTo)
	in.AssignedUserID = normalizeOptionalID(in.AssignedUserID)
	in.Priority = strings.TrimSpace(in.Priority)
	in.Status = strings.TrimSpace(in.Status)

	if in.Priority == "" {
		details["priority"] = "priority is required (Low, Medium, High, Critical)"
	}
	if in.Status == "" {
		details["status"] = "status is required (Open, In Progress, Completed)"
	}

	if in.AssignedUserID != nil && !IsValidUUID(*in.AssignedUserID) {
		details["assigned_user_id"] = "assigned_user_id must be a valid UUID"
	}
	validateCommonTaskFields(in.Title, in.Description, in.AssignedTo, in.Priority, in.Status, details)

	normalizedDue, errMsg := normalizeDueDate(in.DueDate)
	if errMsg != "" {
		details["due_date"] = errMsg
	} else {
		in.DueDate = normalizedDue
	}

	if len(details) > 0 {
		return &ValidationError{Message: "Invalid task update input", Details: details}
	}
	return nil
}

// NormalizeAndValidateFilter validates query filters and sets safe defaults.
func NormalizeAndValidateFilter(f *TaskFilter) error {
	details := make(map[string]string)

	f.Search = strings.TrimSpace(f.Search)
	f.Status = strings.TrimSpace(f.Status)
	f.Priority = strings.TrimSpace(f.Priority)
	f.AssignedTo = strings.TrimSpace(f.AssignedTo)
	f.SortBy = strings.ToLower(strings.TrimSpace(f.SortBy))
	f.SortOrder = strings.ToLower(strings.TrimSpace(f.SortOrder))

	if f.Status != "" && !IsValidStatus(f.Status) {
		details["status"] = "status must be Open, In Progress, or Completed"
	}
	if f.Priority != "" && !IsValidPriority(f.Priority) {
		details["priority"] = "priority must be Low, Medium, High, or Critical"
	}

	if f.SortBy == "" {
		f.SortBy = SortByCreatedAt
	}
	switch f.SortBy {
	case SortByCreatedAt, SortByDueDate, SortByUrgency:
	default:
		details["sort_by"] = "sort_by must be created_at, due_date, or urgency"
	}

	if f.SortOrder == "" {
		if f.SortBy == SortByDueDate || f.SortBy == SortByUrgency {
			f.SortOrder = SortOrderAsc
		} else {
			f.SortOrder = SortOrderDesc
		}
	}
	switch f.SortOrder {
	case SortOrderAsc, SortOrderDesc:
	default:
		details["sort_order"] = "sort_order must be asc or desc"
	}

	if f.Page == 0 {
		f.Page = 1
	} else if f.Page < 1 {
		details["page"] = "page must be >= 1"
	}

	if f.PageSize == 0 {
		f.PageSize = DefaultPageSize
	} else if f.PageSize < 1 || f.PageSize > MaxPageSize {
		details["page_size"] = fmt.Sprintf("page_size must be between 1 and %d", MaxPageSize)
	}

	if len(details) > 0 {
		return &ValidationError{Message: "Invalid filter parameters", Details: details}
	}
	return nil
}

func validateCommonTaskFields(title, description, assignedTo, priority, status string, details map[string]string) {
	if title == "" {
		details["title"] = "title is required"
	} else if len([]rune(title)) > MaxTitleLength {
		details["title"] = fmt.Sprintf("title must not exceed %d characters", MaxTitleLength)
	}

	if len([]rune(description)) > MaxDescriptionLength {
		details["description"] = fmt.Sprintf("description must not exceed %d characters", MaxDescriptionLength)
	}

	if len([]rune(assignedTo)) > MaxAssigneeLength {
		details["assigned_to"] = fmt.Sprintf("assigned_to must not exceed %d characters", MaxAssigneeLength)
	}

	if priority != "" && !IsValidPriority(priority) {
		details["priority"] = "priority must be Low, Medium, High, or Critical"
	}

	if status != "" && !IsValidStatus(status) {
		details["status"] = "status must be Open, In Progress, or Completed"
	}
}

func normalizeDueDate(raw *string) (*string, string) {
	if raw == nil {
		return nil, ""
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, ""
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, "due_date must be a valid date in YYYY-MM-DD format"
	}
	if parsed.Year() < 2000 || parsed.Year() > 2100 {
		return nil, "due_date year must be between 2000 and 2100"
	}
	formatted := parsed.Format("2006-01-02")
	return &formatted, ""
}

func normalizeOptionalID(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
