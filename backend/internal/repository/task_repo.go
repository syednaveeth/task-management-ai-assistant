package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syed/task-assistant/backend/internal/model"
)

// TaskRepository defines persistence operations for tasks and dashboard stats.
type TaskRepository interface {
	Create(ctx context.Context, input model.CreateTaskInput) (model.Task, error)
	GetByID(ctx context.Context, id string) (model.Task, error)
	List(ctx context.Context, filter model.TaskFilter) (model.TaskListResult, error)
	Update(ctx context.Context, id string, input model.UpdateTaskInput) (model.Task, error)
	UpdateStatus(ctx context.Context, id string, status string) (model.Task, error)
	UpdateAssignee(ctx context.Context, id string, assignedTo string) (model.Task, error)
	Delete(ctx context.Context, id string) error
	GetDashboardStats(ctx context.Context) (model.DashboardStats, error)
	ExistsActiveDuplicate(ctx context.Context, title, assignedTo, excludeID string) (bool, error)
}

// PostgresTaskRepository implements TaskRepository using pgxpool and parameterized SQL.
type PostgresTaskRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresTaskRepository constructs a Postgres-backed task repository.
func NewPostgresTaskRepository(pool *pgxpool.Pool) *PostgresTaskRepository {
	return &PostgresTaskRepository{pool: pool}
}

const taskSelectCols = `
	t.id::text,
	t.title,
	t.description,
	t.assigned_user_id::text,
	COALESCE(u.name, t.assigned_to, '') AS assigned_to,
	t.priority,
	t.status,
	t.due_date,
	t.created_at,
	t.updated_at
`

func (r *PostgresTaskRepository) Create(ctx context.Context, input model.CreateTaskInput) (model.Task, error) {
	userID, assignedName, err := r.resolveAssignee(ctx, input.AssignedUserID, input.AssignedTo)
	if err != nil {
		return model.Task{}, err
	}

	const query = `
		INSERT INTO tasks (title, description, assigned_user_id, assigned_to, priority, status, due_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text
	`
	var createdID string
	err = r.pool.QueryRow(ctx, query,
		input.Title,
		input.Description,
		userID,
		assignedName,
		input.Priority,
		input.Status,
		toPgDate(input.DueDate),
	).Scan(&createdID)
	if err != nil {
		return model.Task{}, fmt.Errorf("create task: %w", err)
	}
	return r.GetByID(ctx, createdID)
}

func (r *PostgresTaskRepository) GetByID(ctx context.Context, id string) (model.Task, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM tasks t
		LEFT JOIN users u ON u.id = t.assigned_user_id
		WHERE t.id = $1
	`, taskSelectCols)

	task, err := scanTask(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Task{}, model.ErrNotFound
	}
	return task, err
}

func (r *PostgresTaskRepository) List(ctx context.Context, filter model.TaskFilter) (model.TaskListResult, error) {
	whereClause, args := buildWhereClause(filter)

	countQuery := "SELECT COUNT(*) FROM tasks t LEFT JOIN users u ON u.id = t.assigned_user_id" + whereClause
	var totalItems int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return model.TaskListResult{}, fmt.Errorf("count tasks: %w", err)
	}

	orderClause := buildOrderClause(filter.SortBy, filter.SortOrder)
	limitArgPos := len(args) + 1
	offsetArgPos := len(args) + 2
	offset := (filter.Page - 1) * filter.PageSize

	listQuery := fmt.Sprintf(`
		SELECT %s
		FROM tasks t
		LEFT JOIN users u ON u.id = t.assigned_user_id%s
		%s
		LIMIT $%d OFFSET $%d
	`, taskSelectCols, whereClause, orderClause, limitArgPos, offsetArgPos)

	queryArgs := append(args, filter.PageSize, offset)
	rows, err := r.pool.Query(ctx, listQuery, queryArgs...)
	if err != nil {
		return model.TaskListResult{}, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	items := make([]model.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return model.TaskListResult{}, err
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return model.TaskListResult{}, fmt.Errorf("iterate tasks: %w", err)
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = (totalItems + filter.PageSize - 1) / filter.PageSize
	}

	return model.TaskListResult{
		Items:      items,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}

func (r *PostgresTaskRepository) Update(ctx context.Context, id string, input model.UpdateTaskInput) (model.Task, error) {
	userID, assignedName, err := r.resolveAssignee(ctx, input.AssignedUserID, input.AssignedTo)
	if err != nil {
		return model.Task{}, err
	}

	const query = `
		UPDATE tasks
		SET title = $2,
			description = $3,
			assigned_user_id = $4,
			assigned_to = $5,
			priority = $6,
			status = $7,
			due_date = $8,
			updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, query,
		id,
		input.Title,
		input.Description,
		userID,
		assignedName,
		input.Priority,
		input.Status,
		toPgDate(input.DueDate),
	)
	if err != nil {
		return model.Task{}, fmt.Errorf("update task: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.Task{}, model.ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *PostgresTaskRepository) UpdateStatus(ctx context.Context, id string, status string) (model.Task, error) {
	const query = `
		UPDATE tasks
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, query, id, status)
	if err != nil {
		return model.Task{}, fmt.Errorf("update task status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.Task{}, model.ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *PostgresTaskRepository) UpdateAssignee(ctx context.Context, id string, assignedTo string) (model.Task, error) {
	userID, assignedName, err := r.resolveAssignee(ctx, nil, assignedTo)
	if err != nil {
		return model.Task{}, err
	}

	const query = `
		UPDATE tasks
		SET assigned_user_id = $2, assigned_to = $3, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, query, id, userID, assignedName)
	if err != nil {
		return model.Task{}, fmt.Errorf("update task assignee: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.Task{}, model.ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *PostgresTaskRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM tasks WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *PostgresTaskRepository) GetDashboardStats(ctx context.Context) (model.DashboardStats, error) {
	const query = `
		SELECT
			COUNT(*) AS total_tasks,
			COUNT(*) FILTER (WHERE status = 'Open') AS open_tasks,
			COUNT(*) FILTER (WHERE status = 'In Progress') AS in_progress_tasks,
			COUNT(*) FILTER (WHERE status = 'Completed') AS completed_tasks,
			COUNT(*) FILTER (WHERE due_date IS NOT NULL AND due_date < CURRENT_DATE AND status <> 'Completed') AS overdue_tasks,
			COUNT(*) FILTER (WHERE priority = 'Low') AS low_tasks,
			COUNT(*) FILTER (WHERE priority = 'Medium') AS medium_tasks,
			COUNT(*) FILTER (WHERE priority = 'High') AS high_tasks,
			COUNT(*) FILTER (WHERE priority = 'Critical') AS critical_tasks
		FROM tasks
	`

	var stats model.DashboardStats
	var low, medium, high, critical int

	err := r.pool.QueryRow(ctx, query).Scan(
		&stats.TotalTasks,
		&stats.OpenTasks,
		&stats.InProgressTasks,
		&stats.CompletedTasks,
		&stats.OverdueTasks,
		&low,
		&medium,
		&high,
		&critical,
	)
	if err != nil {
		return model.DashboardStats{}, fmt.Errorf("dashboard stats: %w", err)
	}

	stats.ByPriority = map[string]int{
		model.PriorityLow:      low,
		model.PriorityMedium:   medium,
		model.PriorityHigh:     high,
		model.PriorityCritical: critical,
	}
	return stats, nil
}

func (r *PostgresTaskRepository) ExistsActiveDuplicate(ctx context.Context, title, assignedTo, excludeID string) (bool, error) {
	var query string
	var args []any

	if excludeID != "" {
		query = `
			SELECT EXISTS(
				SELECT 1 FROM tasks t
				LEFT JOIN users u ON u.id = t.assigned_user_id
				WHERE LOWER(TRIM(t.title)) = LOWER(TRIM($1))
				  AND LOWER(TRIM(COALESCE(u.name, t.assigned_to, ''))) = LOWER(TRIM($2))
				  AND t.status <> 'Completed'
				  AND t.id <> $3
			)
		`
		args = []any{title, assignedTo, excludeID}
	} else {
		query = `
			SELECT EXISTS(
				SELECT 1 FROM tasks t
				LEFT JOIN users u ON u.id = t.assigned_user_id
				WHERE LOWER(TRIM(t.title)) = LOWER(TRIM($1))
				  AND LOWER(TRIM(COALESCE(u.name, t.assigned_to, ''))) = LOWER(TRIM($2))
				  AND t.status <> 'Completed'
			)
		`
		args = []any{title, assignedTo}
	}

	var exists bool
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&exists); err != nil {
		return false, fmt.Errorf("check duplicate task: %w", err)
	}
	return exists, nil
}

// resolveAssignee links tasks.assigned_user_id to the users table.
// If assignedUserID is provided, the user must exist; if only a name is provided, it matches or creates a user row.
func (r *PostgresTaskRepository) resolveAssignee(ctx context.Context, assignedUserID *string, assignedTo string) (*string, string, error) {
	if assignedUserID != nil && strings.TrimSpace(*assignedUserID) != "" {
		uid := strings.TrimSpace(*assignedUserID)
		var name string
		err := r.pool.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, uid).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", &model.ValidationError{
				Message: "Invalid task input",
				Details: map[string]string{"assigned_user_id": "selected user does not exist"},
			}
		}
		if err != nil {
			return nil, "", fmt.Errorf("lookup assigned user: %w", err)
		}
		return &uid, name, nil
	}

	trimmedName := strings.TrimSpace(assignedTo)
	if trimmedName == "" {
		return nil, "", nil
	}

	var uid, canonicalName string
	err := r.pool.QueryRow(ctx, `SELECT id::text, name FROM users WHERE LOWER(TRIM(name)) = LOWER(TRIM($1)) LIMIT 1`, trimmedName).Scan(&uid, &canonicalName)
	if err == nil {
		return &uid, canonicalName, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, "", fmt.Errorf("lookup user by name: %w", err)
	}

	const insertUserSQL = `
		INSERT INTO users (name)
		VALUES ($1)
		RETURNING id::text, name
	`
	if err := r.pool.QueryRow(ctx, insertUserSQL, trimmedName).Scan(&uid, &canonicalName); err != nil {
		return nil, "", fmt.Errorf("ensure user for assignee: %w", err)
	}
	return &uid, canonicalName, nil
}

func buildWhereClause(filter model.TaskFilter) (string, []any) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 5)

	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(t.title ILIKE $%d OR t.description ILIKE $%d)", idx, idx))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf("t.status = $%d", len(args)))
	}
	if filter.Priority != "" {
		args = append(args, filter.Priority)
		conditions = append(conditions, fmt.Sprintf("t.priority = $%d", len(args)))
	}
	if filter.AssignedTo != "" {
		args = append(args, "%"+filter.AssignedTo+"%")
		conditions = append(conditions, fmt.Sprintf("COALESCE(u.name, t.assigned_to, '') ILIKE $%d", len(args)))
	}
	if filter.Overdue != nil {
		if *filter.Overdue {
			conditions = append(conditions, "t.due_date IS NOT NULL AND t.due_date < CURRENT_DATE AND t.status <> 'Completed'")
		} else {
			conditions = append(conditions, "(t.due_date IS NULL OR t.due_date >= CURRENT_DATE OR t.status = 'Completed')")
		}
	}

	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

// buildOrderClause strictly maps validated enum fields to fixed SQL ORDER BY clauses.
func buildOrderClause(sortBy, sortOrder string) string {
	dir := "DESC"
	if sortOrder == model.SortOrderAsc {
		dir = "ASC"
	}

	switch sortBy {
	case model.SortByDueDate:
		return fmt.Sprintf("ORDER BY t.due_date %s NULLS LAST, t.created_at DESC", dir)
	case model.SortByUrgency:
		return `ORDER BY
			CASE t.status WHEN 'Completed' THEN 1 ELSE 0 END ASC,
			CASE t.priority
				WHEN 'Critical' THEN 1
				WHEN 'High' THEN 2
				WHEN 'Medium' THEN 3
				ELSE 4
			END ASC,
			t.due_date ASC NULLS LAST,
			t.created_at DESC`
	default:
		return fmt.Sprintf("ORDER BY t.created_at %s", dir)
	}
}

func scanTask(row pgx.Row) (model.Task, error) {
	var task model.Task
	var assignedUserID pgtype.Text
	var due pgtype.Date

	err := row.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&assignedUserID,
		&task.AssignedTo,
		&task.Priority,
		&task.Status,
		&due,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return model.Task{}, err
	}

	if assignedUserID.Valid && strings.TrimSpace(assignedUserID.String) != "" {
		uid := assignedUserID.String
		task.AssignedUserID = &uid
	}
	if due.Valid {
		formatted := due.Time.Format("2006-01-02")
		task.DueDate = &formatted
	}
	return task, nil
}

func toPgDate(dateStr *string) pgtype.Date {
	if dateStr == nil || strings.TrimSpace(*dateStr) == "" {
		return pgtype.Date{Valid: false}
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*dateStr))
	if err != nil {
		return pgtype.Date{Valid: false}
	}
	return pgtype.Date{Time: t, Valid: true}
}
