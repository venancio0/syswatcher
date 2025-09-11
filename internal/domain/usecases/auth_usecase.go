package usecases

import (
	"errors"

	"github.com/gabvc/syswatcher/internal/domain/entities"
	"golang.org/x/crypto/bcrypt"
)

// AuthUseCase handles authentication business logic
type AuthUseCase struct {
	userRepo entities.UserRepository
}

// NewAuthUseCase creates a new AuthUseCase
func NewAuthUseCase(userRepo entities.UserRepository) *AuthUseCase {
	return &AuthUseCase{
		userRepo: userRepo,
	}
}

// RegisterRequest represents user registration data
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest represents user login data
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	User         *entities.User `json:"user"`
}

// Register creates a new user
func (uc *AuthUseCase) Register(req *RegisterRequest) (*AuthResponse, error) {
	// TODO: Implement registration logic
	// 1. Validate input
	// 2. Check if user already exists
	// 3. Hash password
	// 4. Create user
	// 5. Generate tokens
	return nil, errors.New("not implemented")
}

// Login authenticates a user
func (uc *AuthUseCase) Login(req *LoginRequest) (*AuthResponse, error) {
	// TODO: Implement login logic
	// 1. Find user by email
	// 2. Verify password
	// 3. Generate tokens
	return nil, errors.New("not implemented")
}

// ValidatePassword checks if password is correct
func (uc *AuthUseCase) ValidatePassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// HashPassword hashes a password
func (uc *AuthUseCase) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// GenerateTokens creates JWT tokens
func (uc *AuthUseCase) GenerateTokens(user *entities.User) (*AuthResponse, error) {
	// TODO: Implement JWT token generation
	return nil, errors.New("not implemented")
}
