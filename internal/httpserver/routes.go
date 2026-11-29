package httpserver

import (
	"github.com/galaxy-empire-team/auth-api/internal/httpserver/authhandlers"
	"github.com/galaxy-empire-team/auth-api/internal/httpserver/sessionshandlers"
)

func (hs *HttpServer) RegisterRoutes(
	authService authhandlers.AuthService,
	sessionsService sessionshandlers.SessionsService,
) {
	hs.apiRouter.POST("/auth/register", authhandlers.Register(authService))
	hs.apiRouter.POST("/auth/login", authhandlers.Login(authService))
	hs.apiRouter.POST("/auth/refresh", authhandlers.Refresh(authService))

	hs.apiRouter.GET("/sessions/get", sessionshandlers.Get(sessionsService))
}
