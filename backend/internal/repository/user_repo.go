package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syed/task-assistant/backend/internal/model"
)

// UserRepository defines persistence operations for assignable users.
type UserRepository interface {
	List(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id string) (model.User, error)
	GetByName(ctx context.Context, name string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	Create(ctx context.Context, input model.CreateUserInput) (model.User, error)
}

// PostgresUserRepository implements UserRepository using pgxpool and parameterized SQL.
type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepository constructs a Postgres-backed user repository.
func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

func (r *PostgresUserRepository) List(ctx context.Context) ([]model.User, error) {
	const query = `
		SELECT id::text, name, email, role, created_at, updated_at
		FROM users
		ORDER BY LOWER(name) ASC, created_at ASC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	const query = `
		SELECT id::text, name, email, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u model.User
	err := r.pool.QueryRow(ctx, query, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

func (r *PostgresUserRepository) GetByName(ctx context.Context, name string) (model.User, error) {
	const query = `
		SELECT id::text, name, email, role, created_at, updated_at
		FROM users
		WHERE LOWER(TRIM(name)) = LOWER(TRIM($1))
		LIMIT 1
	`
	var u model.User
	err := r.pool.QueryRow(ctx, query, strings.TrimSpace(name)).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by name: %w", err)
	}
	return u, nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	const query = `
		SELECT id::text, name, email, role, created_at, updated_at
		FROM users
		WHERE LOWER(TRIM(email)) = LOWER(TRIM($1))
		LIMIT 1
	`
	var u model.User
	err := r.pool.QueryRow(ctx, query, strings.TrimSpace(email)).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return u, nil
}

func (r *PostgresUserRepository) Create(ctx context.Context, input model.CreateUserInput) (model.User, error) {
	const query = `
		INSERT INTO users (name, email, role)
		VALUES ($1, $2, $3)
		RETURNING id::text, name, email, role, created_at, updated_at
	`
	var u model.User
	err := r.pool.QueryRow(ctx, query, input.Name, input.Email, input.Role).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}
