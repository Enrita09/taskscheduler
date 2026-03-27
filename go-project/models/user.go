package models

import "database/sql"

// User represents a user in the system
type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string // "admin" or "user"
}

// CreateUsersTable creates the users table if it doesn't exist
func CreateUsersTable(db *sql.DB) error {
	query := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL
	);`
	_, err := db.Exec(query)
	return err
}
