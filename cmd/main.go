package main

import (
	"fmt"
	"log"

	"github.com/galaxy-empire-team/auth-api/internal/app"
	"github.com/galaxy-empire-team/auth-api/internal/config"
	"github.com/galaxy-empire-team/auth-api/internal/db"
	"github.com/galaxy-empire-team/auth-api/internal/httpserver"
	authservice "github.com/galaxy-empire-team/auth-api/internal/service/auth"
	sessionsservice "github.com/galaxy-empire-team/auth-api/internal/service/sessions"
	sessionstorage "github.com/galaxy-empire-team/auth-api/internal/storage/session"
	tokenstorage "github.com/galaxy-empire-team/auth-api/internal/storage/token"
	txmanager "github.com/galaxy-empire-team/auth-api/internal/storage/txmanager"
	authstorage "github.com/galaxy-empire-team/auth-api/internal/storage/user"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("config.New(): %w", err)
	}

	ctx, app, err := app.New(cfg.App)
	if err != nil {
		return fmt.Errorf("app.New(): %w", err)
	}

	// initialize pgx infra
	db, err := db.New(ctx, cfg.PgConn)
	if err != nil {
		return fmt.Errorf("db.New(): %w", err)
	}
	defer db.Close()

	// initialize storages
	txManager := txmanager.New(db)
	userStorage := authstorage.New(db)
	tokenStorage := tokenstorage.New(db)
	sessionStorage := sessionstorage.New(db)

	// initialize services
	authService, err := authservice.New(cfg.Cypher, txManager, userStorage, tokenStorage)
	if err != nil {
		return fmt.Errorf("authservice.New(): %w", err)
	}
	sessionsService := sessionsservice.New(sessionStorage)

	// initialize http server
	httpServer, err := httpserver.New(cfg.Cypher, app.ComponentLogger("httpserver"))
	if err != nil {
		return fmt.Errorf("httpserver.New(): %w", err)
	}

	httpServer.RegisterRoutes(authService, sessionsService)

	err = httpServer.Start(ctx, cfg.Server)
	if err != nil {
		return fmt.Errorf("httpServer.Start(): %w", err)
	}

	return nil
}
