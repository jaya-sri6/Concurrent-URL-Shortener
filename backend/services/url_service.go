package services

import (
	"context"
	"errors"
	"time"

	"urlshortener/backend/cache"
	"urlshortener/backend/models"
	"urlshortener/backend/repositories/postgres"
	"urlshortener/backend/utils"

	"github.com/google/uuid"
)

type URLService struct {
	repo      *postgres.Repository
	cache     *cache.RedisCache
	codeLen   int
}

func NewURLService(repo *postgres.Repository, cache *cache.RedisCache, codeLen int) *URLService {
	return &URLService{repo: repo, cache: cache, codeLen: codeLen}
}

type ShortenRequest struct {
	OriginalURL string     `json:"original_url"`
	CustomAlias string     `json:"custom_alias,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

func (s *URLService) Shorten(ctx context.Context, userID string, req *ShortenRequest) (*models.URL, error) {
	if err := utils.ValidateURL(req.OriginalURL); err != nil {
		return nil, err
	}

	shortCode := req.CustomAlias
	if shortCode == "" {
		var err error
		shortCode, err = utils.GenerateCode(s.codeLen)
		if err != nil {
			return nil, err
		}
	}

	urlEntity := &models.URL{
		ID:          uuid.NewString(),
		UserID:      userID,
		OriginalURL: req.OriginalURL,
		ShortCode:   shortCode,
		CustomAlias: req.CustomAlias,
		CreatedAt:   time.Now().UTC(),
		ExpiresAt:   req.ExpiresAt,
		ClickCount:  0,
	}

	if err := s.repo.CreateURL(ctx, urlEntity); err != nil {
		return nil, err
	}

	if err := s.cache.SetURL(ctx, urlEntity, time.Hour*24); err != nil {
		return nil, err
	}

	return urlEntity, nil
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (*models.URL, error) {
	urlEntity, err := s.cache.GetURL(ctx, shortCode)
	if err == nil {
		return urlEntity, nil
	}

	urlEntity, err = s.repo.GetURLByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if urlEntity.ExpiresAt != nil && time.Now().After(*urlEntity.ExpiresAt) {
		return nil, errors.New("link expired")
	}

	ttl := time.Hour * 24
	if urlEntity.ExpiresAt != nil {
		ttl = time.Until(*urlEntity.ExpiresAt)
	}
	_ = s.cache.SetURL(ctx, urlEntity, ttl)
	return urlEntity, nil
}

func (s *URLService) ListForUser(ctx context.Context, userID string) ([]*models.URL, error) {
	return s.repo.ListURLsByUser(ctx, userID)
}

func (s *URLService) Delete(ctx context.Context, id, userID string) error {
	return s.repo.DeleteURL(ctx, id, userID)
}

func (s *URLService) TrackClick(ctx context.Context, shortCode string) error {
	return s.repo.IncrementClickCount(ctx, shortCode)
}
