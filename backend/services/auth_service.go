package services

import (
	"context"
	"errors"
	"time"

	"urlshortener/backend/models"
	"urlshortener/backend/repositories/postgres"
	"urlshortener/backend/utils"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthService struct {
	repo           *postgres.Repository
	jwtSecret      string
	tokenDuration  time.Duration
}

func NewAuthService(repo *postgres.Repository, jwtSecret string, tokenExpiryMinutes int) *AuthService {
	return &AuthService{repo: repo, jwtSecret: jwtSecret, tokenDuration: time.Duration(tokenExpiryMinutes) * time.Minute}
}

type AuthPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *AuthService) Register(ctx context.Context, payload *AuthPayload) (*models.User, error) {
	if err := utils.ValidateEmail(payload.Email); err != nil {
		return nil, err
	}
	if err := utils.ValidatePassword(payload.Password); err != nil {
		return nil, err
	}

	passwordHash, err := utils.HashPassword(payload.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           uuid.NewString(),
		Email:        payload.Email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, payload *AuthPayload) (string, error) {
	user, err := s.repo.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if !utils.VerifyPassword(user.PasswordHash, payload.Password) {
		return "", errors.New("invalid credentials")
	}
	return s.generateToken(user)
}

func (s *AuthService) generateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"exp":   time.Now().Add(s.tokenDuration).Unix(),
		"iat":   time.Now().Unix(),
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return jwtToken.SignedString([]byte(s.jwtSecret))
}
