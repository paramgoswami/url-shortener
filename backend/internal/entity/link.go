package entity

import "time"

type Link struct {
	ID          int32      `json:"id" db:"id"`
	Hash        string     `json:"hash" db:"hash"`
	OriginalURL string     `json:"original_url" db:"original_url"`
	UserID      *int32     `json:"user_id,omitempty" db:"user_id"` // Nullable
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"` // Nullable
	ClickCount  int32      `json:"click_count" db:"click_count"`
}
