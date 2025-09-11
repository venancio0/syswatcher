package entities

import "time"

// Check represents a health check result
type Check struct {
	ID           int64     `json:"id" db:"id"`
	URLID        int       `json:"url_id" db:"url_id"`
	StatusCode   int       `json:"status_code" db:"status_code"`
	ResponseTime int       `json:"response_time_ms" db:"response_time_ms"`
	Success      bool      `json:"success" db:"success"`
	CheckedAt    time.Time `json:"checked_at" db:"checked_at"`
}

// CheckRepository defines the contract for check data operations
type CheckRepository interface {
	Create(check *Check) error
	GetByURLID(urlID int, limit int) ([]*Check, error)
	GetLatestByURLID(urlID int) (*Check, error)
	GetUptimePercentage(urlID int, days int) (float64, error)
}
