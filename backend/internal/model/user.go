package model

import (
	"fmt"
	"strings"
	"time"
)

const (
	MaxUserNameLength  = 100
	MaxUserEmailLength = 255
	MaxUserRoleLength  = 50
)

// User represents an assignable user stored in the PostgreSQL users table.
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserInput holds validated fields for creating a new user.
type CreateUserInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// NormalizeAndValidateCreateUser validates and normalizes user creation payloads.
func NormalizeAndValidateCreateUser(in *CreateUserInput) error {
	details := make(map[string]string)

	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	in.Role = strings.TrimSpace(in.Role)

	if in.Name == "" {
		details["name"] = "name is required"
	} else if len([]rune(in.Name)) > MaxUserNameLength {
		details["name"] = fmt.Sprintf("name must not exceed %d characters", MaxUserNameLength)
	}

	if in.Email == "" {
		details["email"] = "email is required"
	} else if len([]rune(in.Email)) > MaxUserEmailLength {
		details["email"] = fmt.Sprintf("email must not exceed %d characters", MaxUserEmailLength)
	} else if !strings.Contains(in.Email, "@") || !strings.Contains(in.Email, ".") {
		details["email"] = "email must be a valid email address"
	}

	if in.Role == "" {
		in.Role = "Member"
	} else if len([]rune(in.Role)) > MaxUserRoleLength {
		details["role"] = fmt.Sprintf("role must not exceed %d characters", MaxUserRoleLength)
	}

	if len(details) > 0 {
		return &ValidationError{Message: "Invalid user input", Details: details}
	}
	return nil
}
