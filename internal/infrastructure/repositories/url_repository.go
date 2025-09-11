package repositories

import (
	"database/sql"
	"fmt"

	"github.com/gabvc/syswatcher/internal/domain/entities"
)

// urlRepository implements entities.URLRepository
type urlRepository struct {
	db *sql.DB
}

// NewURLRepository creates a new URL repository
func NewURLRepository(db *sql.DB) entities.URLRepository {
	return &urlRepository{db: db}
}

// Create creates a new URL
func (r *urlRepository) Create(url *entities.URL) error {
	query := `
		INSERT INTO urls (user_id, url, name, check_interval, enabled, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err := r.db.QueryRow(query, url.UserID, url.URL, url.Name, url.CheckInterval, url.Enabled, url.CreatedAt).Scan(&url.ID)
	if err != nil {
		return fmt.Errorf("failed to create URL: %w", err)
	}

	return nil
}

// GetByID retrieves a URL by ID
func (r *urlRepository) GetByID(id int) (*entities.URL, error) {
	query := `SELECT id, user_id, url, name, check_interval, enabled, created_at FROM urls WHERE id = $1`

	url := &entities.URL{}
	err := r.db.QueryRow(query, id).Scan(
		&url.ID, &url.UserID, &url.URL, &url.Name, &url.CheckInterval, &url.Enabled, &url.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("URL not found")
		}
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	return url, nil
}

// GetByUserID retrieves all URLs for a user
func (r *urlRepository) GetByUserID(userID int) ([]*entities.URL, error) {
	query := `SELECT id, user_id, url, name, check_interval, enabled, created_at FROM urls WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query URLs: %w", err)
	}
	defer rows.Close()

	var urls []*entities.URL
	for rows.Next() {
		url := &entities.URL{}
		err := rows.Scan(&url.ID, &url.UserID, &url.URL, &url.Name, &url.CheckInterval, &url.Enabled, &url.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan URL: %w", err)
		}
		urls = append(urls, url)
	}

	return urls, nil
}

// Update updates an existing URL
func (r *urlRepository) Update(url *entities.URL) error {
	query := `
		UPDATE urls 
		SET url = $1, name = $2, check_interval = $3, enabled = $4
		WHERE id = $5`

	result, err := r.db.Exec(query, url.URL, url.Name, url.CheckInterval, url.Enabled, url.ID)
	if err != nil {
		return fmt.Errorf("failed to update URL: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("URL not found")
	}

	return nil
}

// Delete deletes a URL
func (r *urlRepository) Delete(id int) error {
	query := `DELETE FROM urls WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete URL: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("URL not found")
	}

	return nil
}

// GetEnabled retrieves all enabled URLs
func (r *urlRepository) GetEnabled() ([]*entities.URL, error) {
	query := `SELECT id, user_id, url, name, check_interval, enabled, created_at FROM urls WHERE enabled = true ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query enabled URLs: %w", err)
	}
	defer rows.Close()

	var urls []*entities.URL
	for rows.Next() {
		url := &entities.URL{}
		err := rows.Scan(&url.ID, &url.UserID, &url.URL, &url.Name, &url.CheckInterval, &url.Enabled, &url.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan URL: %w", err)
		}
		urls = append(urls, url)
	}

	return urls, nil
}
