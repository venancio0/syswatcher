package usecases

import (
	"errors"
	"time"

	"github.com/gabvc/syswatcher/internal/domain/entities"
	"github.com/gabvc/syswatcher/internal/infrastructure/config"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthUseCase handles authentication business logic
type AuthUseCase struct {
	userRepo   entities.UserRepository
	authConfig config.AuthConfig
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
	// TODO: Implement registration business logic
	// 1. Check if user already exists (call userRepo.GetByEmail)
	// 2. Hash password (call uc.HashPassword)
	// 3. Create user (call userRepo.Create)
	// 4. Generate tokens (call uc.GenerateTokens)
	// Note: Input validation is handled by the Handler layer

	userExist, err := uc.userRepo.GetByEmail(req.Email)
	if err == nil {
		return nil, err
	}
	if userExist != nil {
		return nil, errors.New("user already registered")
	}

	hashPwd, err := uc.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	userEntity := entities.User{Email: req.Email, PasswordHash: hashPwd, Plan: "default", CreatedAt: time.Now()}
	err = uc.userRepo.Create(&userEntity)
	if err != nil {
		return nil, err
	}

	response, err := uc.GenerateTokens(&userEntity)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// Login authenticates a user
func (uc *AuthUseCase) Login(req *LoginRequest) (*AuthResponse, error) {
	// TODO: Implement login business logic
	// 1. Find user by email (call userRepo.GetByEmail)
	// 2. Verify password (call uc.ValidatePassword)
	// 3. Generate tokens (call uc.GenerateTokens)
	// Note: Input validation is handled by the Handler layer
	user, err := uc.userRepo.GetByEmail(req.Email)
	if user == nil {
		return nil, errors.New("user not registered")
	}

	if !uc.ValidatePassword(user.PasswordHash, req.Password) {
		return nil, errors.New("password doesnt match")
	}

	response, err := uc.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	return response, nil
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
	// 1. Create access token with user claims
	// 2. Create refresh token
	// 3. Return AuthResponse with both tokens and user info
	// Note: Consider using a JWT library like github.com/golang-jwt/jwt/v5

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Duration(uc.authConfig.Load().JWT.AccessExpiry) * time.Minute).Unix(),
		"iat":     time.Now(),
		"type":    "access",
	})

	tokenString, err := token.SignedString(config.Load().JWT.SecretKey)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.generateRefreshTokens(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{AccessToken: tokenString, RefreshToken: refreshToken.RefreshToken, User: user}, nil
}

func (uc *AuthUseCase) generateRefreshTokens(user *entities.User) (*AuthResponse, error) {
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Duration(uc.authConfig.Load().JWT.RefreshExpiry) * time.Minute).Unix(),
		"iat":     time.Now(),
		"type":    "refresh",
	})

	tokenString, err := refreshToken.SignedString(config.Load().JWT.SecretKey)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{RefreshToken: tokenString, User: user}, nil
}
