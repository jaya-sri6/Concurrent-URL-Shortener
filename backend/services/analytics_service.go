package services

import (
	"context"
	"strings"
	"time"

	"urlshortener/backend/models"
	"urlshortener/backend/repositories/postgres"

	"github.com/google/uuid"
)

type AnalyticsService struct {
	repo      *postgres.Repository
	queue     chan *models.AnalyticsEvent
}

func NewAnalyticsService(repo *postgres.Repository) *AnalyticsService {
	s := &AnalyticsService{repo: repo, queue: make(chan *models.AnalyticsEvent, 200)}
	for i := 0; i < 4; i++ {
		go s.worker()
	}
	return s
}

func (s *AnalyticsService) worker() {
	for event := range s.queue {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = s.repo.SaveAnalyticsEvent(ctx, event)
		cancel()
	}
}

func (s *AnalyticsService) Record(ctx context.Context, url *models.URL, remoteIP, userAgent, referrer string) {
	event := &models.AnalyticsEvent{
		ID:        uuid.NewString(),
		URLID:     url.ID,
		ShortCode: url.ShortCode,
		VisitorIP: remoteIP,
		UserAgent: userAgent,
		Referrer:  referrer,
		Country:   s.detectCountry(remoteIP),
		Device:    s.detectDevice(userAgent),
		Browser:   s.detectBrowser(userAgent),
		CreatedAt: time.Now().UTC(),
	}
	select {
	case s.queue <- event:
	default:
	}
}

func (s *AnalyticsService) GetByShortCode(ctx context.Context, shortCode string) ([]*models.AnalyticsEvent, error) {
	return s.repo.AnalyticsByShortCode(ctx, shortCode)
}

func (s *AnalyticsService) detectCountry(ip string) string {
	if ip == "" {
		return "unknown"
	}
	return "unknown"
}

func (s *AnalyticsService) detectDevice(agent string) string {
	agent = strings.ToLower(agent)
	switch {
	case strings.Contains(agent, "mobile"):
		return "mobile"
	case strings.Contains(agent, "tablet"):
		return "tablet"
	default:
		return "desktop"
	}
}

func (s *AnalyticsService) detectBrowser(agent string) string {
	agent = strings.ToLower(agent)
	switch {
	case strings.Contains(agent, "chrome"):
		return "chrome"
	case strings.Contains(agent, "firefox"):
		return "firefox"
	case strings.Contains(agent, "safari") && !strings.Contains(agent, "chrome"):
		return "safari"
	default:
		return "other"
	}
}
