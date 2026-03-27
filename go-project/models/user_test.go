package models

import (
	"testing"
)

// Table-driven test for User struct
func TestUserCreation(t *testing.T) {
	// Table-driven test
	tests := []struct {
		name     string
		id       int
		username string
		role     string
		wantOK   bool
	}{
		{
			name:     "Valid admin user",
			id:       1,
			username: "admin",
			role:     "admin",
			wantOK:   true,
		},
		{
			name:     "Valid regular user",
			id:       2,
			username: "john_doe",
			role:     "user",
			wantOK:   true,
		},
		{
			name:     "User with empty username",
			id:       3,
			username: "",
			role:     "user",
			wantOK:   true, // Creation doesn't validate, DB does
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := User{
				ID:       tt.id,
				Username: tt.username,
				Role:     tt.role,
			}

			if user.ID != tt.id {
				t.Errorf("Expected ID %d, got %d", tt.id, user.ID)
			}

			if user.Username != tt.username {
				t.Errorf("Expected username %s, got %s", tt.username, user.Username)
			}

			if user.Role != tt.role {
				t.Errorf("Expected role %s, got %s", tt.role, user.Role)
			}
		})
	}
}

// Test unique constraint error detection
func TestIsUniqueConstraintError(t *testing.T) {
	tests := []struct {
		name    string
		errMsg  string
		wantErr bool
	}{
		{
			name:    "Valid unique constraint error",
			errMsg:  "UNIQUE constraint failed: users.username",
			wantErr: true,
		},
		{
			name:    "Different SQL error",
			errMsg:  "database is locked",
			wantErr: false,
		},
		{
			name:    "Nil error",
			errMsg:  "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.errMsg != "" {
				err = NewCustomError(tt.errMsg)
			}

			result := IsUniqueConstraintError(err)
			if result != tt.wantErr {
				t.Errorf("IsUniqueConstraintError(%v) = %v, want %v", tt.errMsg, result, tt.wantErr)
			}
		})
	}
}

// Helper to create custom error
type CustomError struct {
	msg string
}

func NewCustomError(msg string) error {
	return &CustomError{msg: msg}
}

func (e *CustomError) Error() string {
	return e.msg
}
