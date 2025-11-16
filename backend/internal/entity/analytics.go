package entity

import "time"

type Analytics struct {
	ID        int32     `json:"id" db:"id"`
	LinkID    int32     `json:"link_id" db:"link_id"`
	ClickedAt time.Time `json:"clicked_at" db:"clicked_at"`
	IPAddress *string   `json:"ip_address,omitempty" db:"ip_address"` // Nullable (INET can be null)
	UserAgent *string   `json:"user_agent,omitempty" db:"user_agent"` // Nullable
	Referrer  *string   `json:"referrer,omitempty" db:"referrer"`     // Nullable
	Country   *string   `json:"country,omitempty" db:"country"`       // Nullable
}
