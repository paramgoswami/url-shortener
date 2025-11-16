package postgres

import (
	"database/sql"
	"fmt"
	"time"
	"url-shortener/backend/internal/constants"
	"url-shortener/backend/internal/entity"
)

// CreateUser creates a new user in the database
func CreateUser(user *entity.User) error {
	db := GetPostgreSQLDB()
	if db == nil {
		return constants.ErrDatabaseNotInitialized
	}

	query := `
		INSERT INTO users (email, password_hash, created_at)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	now := time.Now()
	var id int32
	err := db.QueryRow(query, user.Email, user.PasswordHash, now).Scan(&id)
	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrUserCreateFailed, err)
	}

	user.ID = id
	user.CreatedAt = now
	return nil
}

// GetUserByEmail retrieves a user by email address
func GetUserByEmail(email string) (*entity.User, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not initialized")
	}

	user := &entity.User{}
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = $1
	`

	err := db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, constants.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrUserGetFailed, err)
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func GetUserByID(userID int32) (*entity.User, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not initialized")
	}

	user := &entity.User{}
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE id = $1
	`

	err := db.QueryRow(query, userID).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, constants.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrUserGetFailed, err)
	}

	return user, nil
}

// EmailExists checks if an email already exists in the database
func EmailExists(email string) (bool, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return false, constants.ErrDatabaseNotInitialized
	}

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("%w: %v", constants.ErrEmailExistsCheckFailed, err)
	}
	return exists, nil
}
