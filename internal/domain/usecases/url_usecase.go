package usecases

import (
	"errors"

	"github.com/gabvc/syswatcher/internal/domain/entities"
)

// URLUseCase handles URL monitoring business logic
type URLUseCase struct {
	urlRepo   entities.URLRepository
	checkRepo entities.CheckRepository
}

// NewURLUseCase creates a new URLUseCase
func NewURLUseCase(urlRepo entities.URLRepository, checkRepo entities.CheckRepository) *URLUseCase {
	return &URLUseCase{
		urlRepo:   urlRepo,
		checkRepo: checkRepo,
	}
}

// CreateURLRequest represents URL creation data
type CreateURLRequest struct {
	UserID        int    `json:"user_id"`
	URL           string `json:"url"`
	Name          string `json:"name"`
	CheckInterval int    `json:"check_interval"`
}

// UpdateURLRequest represents URL update data
type UpdateURLRequest struct {
	Name          string `json:"name"`
	CheckInterval int    `json:"check_interval"`
	Enabled       bool   `json:"enabled"`
}

// CreateURL creates a new monitored URL
func (uc *URLUseCase) CreateURL(req *CreateURLRequest) (*entities.URL, error) {
	// TODO: Implement URL creation business logic
	// 1. Check user limits based on plan (call userRepo.GetByID to get plan)
	// 2. Create URL entity with current timestamp
	// 3. Save to repository (call urlRepo.Create)
	// Note: URL format validation is handled by the Handler layer
	return nil, errors.New("not implemented")
}

// GetUserURLs retrieves all URLs for a user
func (uc *URLUseCase) GetUserURLs(userID int) ([]*entities.URL, error) {
	// TODO: Implement get user URLs business logic
	// 1. Call urlRepo.GetByUserID(userID)
	// 2. Return the list of URLs
	return nil, errors.New("not implemented")
}

// GetURL retrieves a specific URL
func (uc *URLUseCase) GetURL(id int, userID int) (*entities.URL, error) {
	// TODO: Implement get URL business logic
	// 1. Get URL by ID (call urlRepo.GetByID)
	// 2. Verify ownership (check if url.UserID == userID)
	// 3. Return URL if owned by user
	return nil, errors.New("not implemented")
}

// UpdateURL updates an existing URL
func (uc *URLUseCase) UpdateURL(id int, userID int, req *UpdateURLRequest) (*entities.URL, error) {
	// TODO: Implement URL update business logic
	// 1. Get URL by ID (call urlRepo.GetByID)
	// 2. Verify ownership (check if url.UserID == userID)
	// 3. Update URL fields
	// 4. Save to repository (call urlRepo.Update)
	return nil, errors.New("not implemented")
}

// DeleteURL removes a URL
func (uc *URLUseCase) DeleteURL(id int, userID int) error {
	// TODO: Implement URL deletion business logic
	// 1. Get URL by ID (call urlRepo.GetByID)
	// 2. Verify ownership (check if url.UserID == userID)
	// 3. Delete URL (call urlRepo.Delete)
	return errors.New("not implemented")
}

// GetURLStatus retrieves the latest status for a URL
func (uc *URLUseCase) GetURLStatus(urlID int, userID int) (*entities.Check, error) {
	// TODO: Implement get URL status business logic
	// 1. Verify URL ownership (call urlRepo.GetByID and check UserID)
	// 2. Get latest check (call checkRepo.GetLatestByURLID)
	// 3. Return the latest check result
	return nil, errors.New("not implemented")
}

// GetURLHistory retrieves check history for a URL
func (uc *URLUseCase) GetURLHistory(urlID int, userID int, days int) ([]*entities.Check, error) {
	// TODO: Implement get URL history business logic
	// 1. Verify URL ownership (call urlRepo.GetByID and check UserID)
	// 2. Get check history (call checkRepo.GetByURLID with limit)
	// 3. Return the list of checks
	return nil, errors.New("not implemented")
}

// GetUptimePercentage calculates uptime percentage for a URL
func (uc *URLUseCase) GetUptimePercentage(urlID int, userID int, days int) (float64, error) {
	// TODO: Implement uptime calculation business logic
	// 1. Verify URL ownership (call urlRepo.GetByID and check UserID)
	// 2. Calculate uptime percentage (call checkRepo.GetUptimePercentage)
	// 3. Return the uptime percentage
	return 0, errors.New("not implemented")
}
