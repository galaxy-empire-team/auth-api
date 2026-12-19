package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/galaxy-empire-team/auth-api/internal/config"
	"github.com/galaxy-empire-team/auth-api/internal/httpserver/middleware"
)

type HttpServer struct {
	server    *gin.Engine
	apiRouter *gin.RouterGroup

	authMiddleware gin.HandlerFunc

	logger *zap.Logger
}

func New(cfg config.Cypher, logger *zap.Logger) (*HttpServer, error) {
	gin.SetMode(gin.ReleaseMode)

	server := gin.New()

	server.Use(
		gin.Recovery(),
		middleware.UseCustomWriter(),
		middleware.HideInternalError(logger),
		middleware.LoggingMiddleware(logger),
	)

	authMiddleware, err := middleware.Authorization(cfg.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("middleware.Authorization(): %w", err)
	}

	return &HttpServer{
		server:         server,
		apiRouter:      server.Group("/api/v1"),
		authMiddleware: authMiddleware,
		logger:         logger,
	}, nil
}

func (s *HttpServer) Start(ctx context.Context, cfg config.Server) error {
	srv := &http.Server{
		Addr:              cfg.Endpoint,
		Handler:           s.server,
		ReadTimeout:       120 * time.Second,
		ReadHeaderTimeout: 120 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		s.logger.Info("---  start server  ---")

		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-ctx.Done()

	s.logger.Info("--- stop server ---")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := srv.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("server.Shutdown(): %w", err)
	}

	return nil
}
