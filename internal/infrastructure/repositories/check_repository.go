package repositories

import (
	"database/sql"
	"fmt"

	"github.com/gabvc/syswatcher/internal/domain/entities"
)

// checkRepository implements entities.CheckRepository
type checkRepository struct {
	db *sql.DB
}

// NewCheckRepository creates a new check repository
func NewCheckRepository(db *sql.DB) entities.CheckRepository {
	return &checkRepository{db: db}
}

// Create creates a new check
func (r *checkRepository) Create(check *entities.Check) error {
	query := `
		INSERT INTO checks (url_id, status_code, response_time_ms, success, checked_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	err := r.db.QueryRow(query, check.URLID, check.StatusCode, check.ResponseTime, check.Success, check.CheckedAt).Scan(&check.ID)
	if err != nil {
		return fmt.Errorf("failed to create check: %w", err)
	}

	return nil
}

// GetByURLID retrieves checks for a URL
func (r *checkRepository) GetByURLID(urlID int, limit int) ([]*entities.Check, error) {
	query := `
		SELECT id, url_id, status_code, response_time_ms, success, checked_at 
		FROM checks 
		WHERE url_id = $1 
		ORDER BY checked_at DESC 
		LIMIT $2`

	rows, err := r.db.Query(query, urlID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query checks: %w", err)
	}
	defer rows.Close()

	var checks []*entities.Check
	for rows.Next() {
		check := &entities.Check{}
		err := rows.Scan(&check.ID, &check.URLID, &check.StatusCode, &check.ResponseTime, &check.Success, &check.CheckedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan check: %w", err)
		}
		checks = append(checks, check)
	}

	return checks, nil
}

// GetLatestByURLID retrieves the latest check for a URL
func (r *checkRepository) GetLatestByURLID(urlID int) (*entities.Check, error) {
	query := `
		SELECT id, url_id, status_code, response_time_ms, success, checked_at 
		FROM checks 
		WHERE url_id = $1 
		ORDER BY checked_at DESC 
		LIMIT 1`

	check := &entities.Check{}
	err := r.db.QueryRow(query, urlID).Scan(
		&check.ID, &check.URLID, &check.StatusCode, &check.ResponseTime, &check.Success, &check.CheckedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no checks found for URL")
		}
		return nil, fmt.Errorf("failed to get latest check: %w", err)
	}

	return check, nil
}

// GetUptimePercentage calculates uptime percentage for a URL
func (r *checkRepository) GetUptimePercentage(urlID int, days int) (float64, error) {
	query := `
		SELECT 
			100.0 * SUM(CASE WHEN success THEN 1 ELSE 0 END) / COUNT(*) AS uptime_percent
		FROM checks
		WHERE url_id = $1
		AND checked_at >= now() - interval '%d days'`

	var uptime float64
	err := r.db.QueryRow(fmt.Sprintf(query, days), urlID).Scan(&uptime)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no checks found for URL in the specified period")
		}
		return 0, fmt.Errorf("failed to calculate uptime: %w", err)
	}

	return uptime, nil
}
