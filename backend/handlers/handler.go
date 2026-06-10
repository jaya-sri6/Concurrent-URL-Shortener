package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"urlshortener/backend/internal/config"
	"urlshortener/backend/services"
	"urlshortener/backend/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	authSvc      *services.AuthService
	urlSvc       *services.URLService
	analyticsSvc *services.AnalyticsService
	cfg          *config.Config
}

func NewHandler(authSvc *services.AuthService, urlSvc *services.URLService, analyticsSvc *services.AnalyticsService, cfg *config.Config) *Handler {
	return &Handler{authSvc: authSvc, urlSvc: urlSvc, analyticsSvc: analyticsSvc, cfg: cfg}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type shortenRequest struct {
	OriginalURL string    `json:"original_url" binding:"required,url"`
	CustomAlias string    `json:"custom_alias,omitempty"`
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now().UTC()})
}

func (h *Handler) Register(c *gin.Context) {
	var payload registerRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.authSvc.Register(c.Request.Context(), &services.AuthPayload{Email: payload.Email, Password: payload.Password})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": user.ID, "email": user.Email})
}

func (h *Handler) Login(c *gin.Context) {
	var payload loginRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	claims := &services.AuthPayload{Email: payload.Email, Password: payload.Password}
	token, err := h.authSvc.Login(c.Request.Context(), claims)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *Handler) ShortenURL(c *gin.Context) {
	var payload shortenRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetString("user_id")
	expiresAt := (*time.Time)(nil)
	if !payload.ExpiresAt.IsZero() {
		expiresAt = &payload.ExpiresAt
	}
	url, err := h.urlSvc.Shorten(c.Request.Context(), userID, &services.ShortenRequest{OriginalURL: payload.OriginalURL, CustomAlias: strings.TrimSpace(payload.CustomAlias), ExpiresAt: expiresAt})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"url": url})
}

func (h *Handler) ListURLs(c *gin.Context) {
	userID := c.GetString("user_id")
	urls, err := h.urlSvc.ListForUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

func (h *Handler) DeleteURL(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")
	if err := h.urlSvc.Delete(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Redirect(c *gin.Context) {
	shortCode := c.Param("shortCode")
	urlEntity, err := h.urlSvc.Resolve(c.Request.Context(), shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "short link not found"})
		return
	}

	remoteIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	referrer := c.GetHeader("Referer")
	if referrer == "" {
		referrer = "direct"
	}
	go func() {
		_ = h.urlSvc.TrackClick(context.Background(), urlEntity.ShortCode)
		h.analyticsSvc.Record(context.Background(), urlEntity, remoteIP, userAgent, referrer)
	}()

	c.Redirect(http.StatusFound, urlEntity.OriginalURL)
}

func (h *Handler) GetAnalytics(c *gin.Context) {
	shortCode := c.Param("shortCode")
	data, err := h.analyticsSvc.GetByShortCode(c.Request.Context(), shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"analytics": data})
}
