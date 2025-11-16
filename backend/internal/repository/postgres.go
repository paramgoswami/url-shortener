package repository

import (
	"database/sql"
	"fmt"
)

var db *sql.DB

func InitiateDBConnection(databaseURL string) error {
	var err error
	db, err = sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	return nil
}

func CloseDBConnection() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func GetPostgreSQLDB() *sql.DB {
	return db
}
