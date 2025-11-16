package postgres

import (
	"database/sql"
	"fmt"
	"time"
	"url-shortener/backend/internal/constants"
	"url-shortener/backend/internal/entity"
)

func CreateLink(link *entity.Link) error {
	db := GetPostgreSQLDB()
	if db == nil {
		return constants.ErrDatabaseNotInitialized
	}
	query := `
		INSERT INTO links (hash, original_url, user_id, created_at,updated_at, expires_at, click_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	now := time.Now()
	var id int32
	err := db.QueryRow(query, link.Hash, link.OriginalURL, link.UserID, now, now, link.ExpiresAt, link.ClickCount).Scan(&id)
	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrLinkCreateFailed, err)
	}
	link.ID = id
	link.CreatedAt = now
	link.UpdatedAt = now
	return nil
}

func HashExists(hash string) (bool, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return false, constants.ErrDatabaseNotInitialized
	}

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM links WHERE hash = $1)`
	err := db.QueryRow(query, hash).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("%w: %v", constants.ErrHashExists, err)
	}
	return exists, nil
}

// Get link by hash
func GetLinkByHash(hash string) (*entity.Link, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, constants.ErrDatabaseNotInitialized
	}

	link := &entity.Link{}
	query := `
		SELECT id, hash, original_url, user_id, created_at, updated_at, expires_at, click_count
		FROM links
		WHERE hash = $1
	`

	err := db.QueryRow(query, hash).Scan(
		&link.ID,
		&link.Hash,
		&link.OriginalURL,
		&link.UserID,
		&link.CreatedAt,
		&link.UpdatedAt,
		&link.ExpiresAt,
		&link.ClickCount,
	)

	if err == sql.ErrNoRows {
		return nil, constants.ErrLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
	}

	return link, nil
}

// GetLinksByUserID retrieves all links for a specific user
func GetLinksByUserID(userID int32) ([]entity.Link, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, constants.ErrDatabaseNotInitialized
	}

	query := `
		SELECT id, hash, original_url, user_id, created_at, updated_at, expires_at, click_count
		FROM links
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
	}
	defer rows.Close()

	var links []entity.Link
	for rows.Next() {
		var link entity.Link
		err := rows.Scan(
			&link.ID,
			&link.Hash,
			&link.OriginalURL,
			&link.UserID,
			&link.CreatedAt,
			&link.UpdatedAt,
			&link.ExpiresAt,
			&link.ClickCount,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
		}
		links = append(links, link)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
	}

	return links, nil
}

// DeleteLink deletes a link by hash
func DeleteLink(hash string, userID *int32) error {
	db := GetPostgreSQLDB()
	if db == nil {
		return fmt.Errorf("database connection not initialized")
	}

	var query string
	var args []interface{}

	// If userID is provided, ensure the link belongs to that user
	if userID != nil {
		query = `DELETE FROM links WHERE hash = $1 AND user_id = $2`
		args = []interface{}{hash, *userID}
	} else {
		query = `DELETE FROM links WHERE hash = $1`
		args = []interface{}{hash}
	}

	result, err := db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrLinkDeleteFailed, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrLinkDeleteFailed, err)
	}

	if rowsAffected == 0 {
		return constants.ErrLinkNotFoundOrDenied
	}

	return nil
}

// IncrementClickCount increments the click count for a link
func IncrementClickCount(linkID int32) error {
	db := GetPostgreSQLDB()
	if db == nil {
		return constants.ErrDatabaseNotInitialized
	}

	query := `UPDATE links SET click_count = click_count + 1 WHERE id = $1`
	_, err := db.Exec(query, linkID)
	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
	}

	return nil
}

// GetLinkByID retrieves a link by its ID
func GetLinkByID(linkID int32) (*entity.Link, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, constants.ErrDatabaseNotInitialized
	}

	link := &entity.Link{}
	query := `
		SELECT id, hash, original_url, user_id, created_at, updated_at, expires_at, click_count
		FROM links
		WHERE id = $1
	`

	err := db.QueryRow(query, linkID).Scan(
		&link.ID,
		&link.Hash,
		&link.OriginalURL,
		&link.UserID,
		&link.CreatedAt,
		&link.UpdatedAt,
		&link.ExpiresAt,
		&link.ClickCount,
	)

	if err == sql.ErrNoRows {
		return nil, constants.ErrLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
	}

	return link, nil
}
