package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"urlshortener/backend/cache"
	"urlshortener/backend/handlers"
	"urlshortener/backend/internal/config"
	"urlshortener/backend/internal/logger"
	"urlshortener/backend/middleware"
	"urlshortener/backend/repositories/postgres"
	"urlshortener/backend/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.LogLevel)
	log := logger.Sugar()

	db, err := postgres.NewPool(cfg.PostgresDSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer db.Close(context.Background())

	rds, err := cache.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect redis")
	}
	defer rds.Close()

	repo := postgres.NewRepository(db)
	urlCache := cache.NewRedisCache(rds)

	authSvc := services.NewAuthService(repo, cfg.JWTSecret, cfg.TokenExpiryMinutes)
	urlSvc := services.NewURLService(repo, urlCache, cfg.ShortCodeLength)
	analyticsSvc := services.NewAnalyticsService(repo)

	handler := handlers.NewHandler(authSvc, urlSvc, analyticsSvc, cfg)

	router := gin.New()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.Recovery(log))
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	pprof.Register(router)
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	router.GET("/health", handler.Health)

	router.POST("/api/auth/register", handler.Register)
	router.POST("/api/auth/login", handler.Login)

	authGroup := router.Group("/api")
	authGroup.Use(middleware.RateLimiter(cfg.RateLimitRequests, cfg.RateLimitWindow))
	authGroup.Use(middleware.JWTMiddleware(cfg.JWTSecret))
	{
		authGroup.POST("/url/shorten", handler.ShortenURL)
		authGroup.GET("/url/all", handler.ListURLs)
		authGroup.DELETE("/url/:id", handler.DeleteURL)
		authGroup.GET("/analytics/:shortCode", handler.GetAnalytics)
	}

	router.GET("/:shortCode", handler.Redirect)

	server := &httpServer{router: router, addr: fmt.Sprintf(":%d", cfg.Port), logger: log}
	server.run()
}

type httpServer struct {
	router *gin.Engine
	addr   string
	logger *zerolog.Logger
}

func (s *httpServer) run() {
	srv := &http.Server{
		Addr:    s.addr,
		Handler: s.router,
	}

	go func() {
		s.logger.Info().Str("addr", s.addr).Msg("starting api server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Fatal().Err(err).Msg("server startup failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	s.logger.Info().Msg("received shutdown signal")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		s.logger.Error().Err(err).Msg("graceful shutdown failed")
	}
}
