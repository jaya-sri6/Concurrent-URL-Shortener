package postgres

import (
	"context"
	"errors"
	"time"

	"urlshortener/backend/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewPool(dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	config.MaxConns = 25
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	return pgxpool.NewWithConfig(context.Background(), config)
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateUser(ctx context.Context, user *models.User) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users(id, email, password_hash, created_at) VALUES($1, $2, $3, $4)
	`, user.ID, user.Email, user.PasswordHash, user.CreatedAt)
	return err
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`, email)
	user := &models.User{}
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, email, password_hash, created_at FROM users WHERE id = $1`, id)
	user := &models.User{}
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) CreateURL(ctx context.Context, url *models.URL) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO urls(id, user_id, original_url, short_code, custom_alias, created_at, expires_at, click_count) VALUES($1,$2,$3,$4,$5,$6,$7,$8)
	`, url.ID, url.UserID, url.OriginalURL, url.ShortCode, url.CustomAlias, url.CreatedAt, url.ExpiresAt, url.ClickCount)
	return err
}

func (r *Repository) GetURLByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, original_url, short_code, custom_alias, created_at, expires_at, click_count FROM urls WHERE short_code = $1
	`, shortCode)
	url := &models.URL{}
	if err := row.Scan(&url.ID, &url.UserID, &url.OriginalURL, &url.ShortCode, &url.CustomAlias, &url.CreatedAt, &url.ExpiresAt, &url.ClickCount); err != nil {
		return nil, err
	}
	return url, nil
}

func (r *Repository) ListURLsByUser(ctx context.Context, userID string) ([]*models.URL, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, original_url, short_code, custom_alias, created_at, expires_at, click_count FROM urls WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	urls := make([]*models.URL, 0)
	for rows.Next() {
		url := &models.URL{}
		if err := rows.Scan(&url.ID, &url.UserID, &url.OriginalURL, &url.ShortCode, &url.CustomAlias, &url.CreatedAt, &url.ExpiresAt, &url.ClickCount); err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, nil
}

func (r *Repository) DeleteURL(ctx context.Context, id, userID string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM urls WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("url not found or unauthorized")
	}
	return nil
}

func (r *Repository) IncrementClickCount(ctx context.Context, shortCode string) error {
	_, err := r.pool.Exec(ctx, `UPDATE urls SET click_count = click_count + 1 WHERE short_code = $1`, shortCode)
	return err
}

func (r *Repository) SaveAnalyticsEvent(ctx context.Context, event *models.AnalyticsEvent) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO analytics(id, url_id, short_code, visitor_ip, user_agent, referrer, country, device, browser, created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, event.ID, event.URLID, event.ShortCode, event.VisitorIP, event.UserAgent, event.Referrer, event.Country, event.Device, event.Browser, event.CreatedAt)
	return err
}

func (r *Repository) AnalyticsByShortCode(ctx context.Context, shortCode string) ([]*models.AnalyticsEvent, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, url_id, short_code, visitor_ip, user_agent, referrer, country, device, browser, created_at FROM analytics WHERE short_code = $1 ORDER BY created_at DESC LIMIT 200`, shortCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]*models.AnalyticsEvent, 0)
	for rows.Next() {
		event := &models.AnalyticsEvent{}
		if err := rows.Scan(&event.ID, &event.URLID, &event.ShortCode, &event.VisitorIP, &event.UserAgent, &event.Referrer, &event.Country, &event.Device, &event.Browser, &event.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, event)
	}
	return results, nil
}
