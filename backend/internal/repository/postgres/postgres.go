package postgres

import (
	"database/sql"
	"fmt"
	"url-shortener/backend/internal/constants"
)

var db *sql.DB

func InitiateDBConnection(databaseURL string) error {
	var err error
	db, err = sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrDatabaseOpenFailed, err)
	}
	if err := db.Ping(); err != nil {
		return fmt.Errorf("%w: %v", constants.ErrDatabasePingFailed, err)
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
