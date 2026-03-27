package models

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

// InitDB initializes the SQLite database and returns the connection
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
