package entities

import "time"

// URL represents a monitored URL
type URL struct {
	ID            int       `json:"id" db:"id"`
	UserID        int       `json:"user_id" db:"user_id"`
	URL           string    `json:"url" db:"url"`
	Name          string    `json:"name" db:"name"`
	CheckInterval int       `json:"check_interval" db:"check_interval"` // in minutes
	Enabled       bool      `json:"enabled" db:"enabled"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// URLRepository defines the contract for URL data operations
type URLRepository interface {
	Create(url *URL) error
	GetByID(id int) (*URL, error)
	GetByUserID(userID int) ([]*URL, error)
	Update(url *URL) error
	Delete(id int) error
	GetEnabled() ([]*URL, error)
}
