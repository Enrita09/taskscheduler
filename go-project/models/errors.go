package models

import "strings"

// IsUniqueConstraintError checks if an error is a unique constraint violation (SQLite)
func IsUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
