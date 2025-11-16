package postgres

import (
	"fmt"
	"url-shortener/backend/internal/constants"
	"url-shortener/backend/internal/entity"
)

// CreateAnalytics creates a new analytics record
func CreateAnalytics(analytics *entity.Analytics) error {
	db := GetPostgreSQLDB()
	if db == nil {
		return constants.ErrDatabaseNotInitialized
	}

	query := `
		INSERT INTO analytics (link_id, clicked_at, ip_address, user_agent, referrer, country)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var id int32
	err := db.QueryRow(
		query,
		analytics.LinkID,
		analytics.ClickedAt,
		analytics.IPAddress,
		analytics.UserAgent,
		analytics.Referrer,
		analytics.Country,
	).Scan(&id)

	if err != nil {
		return fmt.Errorf("%w: %v", constants.ErrAnalyticsCreateFailed, err)
	}

	analytics.ID = id
	return nil
}

// GetAnalyticsByLinkID retrieves all analytics records for a specific link
func GetAnalyticsByLinkID(linkID int32) ([]entity.Analytics, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, constants.ErrDatabaseNotInitialized
	}

	query := `
		SELECT id, link_id, clicked_at, ip_address, user_agent, referrer, country
		FROM analytics
		WHERE link_id = $1
		ORDER BY clicked_at DESC
	`

	rows, err := db.Query(query, linkID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrAnalyticsQueryFailed, err)
	}
	defer rows.Close()

	var analyticsList []entity.Analytics
	for rows.Next() {
		var analytics entity.Analytics
		err := rows.Scan(
			&analytics.ID,
			&analytics.LinkID,
			&analytics.ClickedAt,
			&analytics.IPAddress,
			&analytics.UserAgent,
			&analytics.Referrer,
			&analytics.Country,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", constants.ErrAnalyticsScanFailed, err)
		}
		analyticsList = append(analyticsList, analytics)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrAnalyticsQueryFailed, err)
	}

	return analyticsList, nil
}

// GetAnalyticsByHash retrieves analytics for a link by its hash
// This is a convenience method that first gets the link, then gets its analytics
func GetAnalyticsByHash(hash string) ([]entity.Analytics, error) {
	link, err := GetLinkByHash(hash)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrLinkGetFailed, err)
	}

	return GetAnalyticsByLinkID(link.ID)
}

// GetAnalyticsCountByLinkID returns the total count of clicks for a link
func GetAnalyticsCountByLinkID(linkID int32) (int64, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return 0, constants.ErrDatabaseNotInitialized
	}

	var count int64
	query := `SELECT COUNT(*) FROM analytics WHERE link_id = $1`
	err := db.QueryRow(query, linkID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", constants.ErrAnalyticsCountFailed, err)
	}

	return count, nil
}

// GetAnalyticsByDateRange retrieves analytics for a link within a date range
func GetAnalyticsByDateRange(linkID int32, startDate, endDate string) ([]entity.Analytics, error) {
	db := GetPostgreSQLDB()
	if db == nil {
		return nil, constants.ErrDatabaseNotInitialized
	}

	query := `
		SELECT id, link_id, clicked_at, ip_address, user_agent, referrer, country
		FROM analytics
		WHERE link_id = $1 AND clicked_at >= $2 AND clicked_at <= $3
		ORDER BY clicked_at DESC
	`

	rows, err := db.Query(query, linkID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query analytics: %w", err)
	}
	defer rows.Close()

	var analyticsList []entity.Analytics
	for rows.Next() {
		var analytics entity.Analytics
		err := rows.Scan(
			&analytics.ID,
			&analytics.LinkID,
			&analytics.ClickedAt,
			&analytics.IPAddress,
			&analytics.UserAgent,
			&analytics.Referrer,
			&analytics.Country,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", constants.ErrAnalyticsScanFailed, err)
		}
		analyticsList = append(analyticsList, analytics)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", constants.ErrAnalyticsQueryFailed, err)
	}

	return analyticsList, nil
}
