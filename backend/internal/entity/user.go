package entity

import "time"

type User struct {
	ID           int32     `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"` // "-" means don't include in JSON (security)
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
