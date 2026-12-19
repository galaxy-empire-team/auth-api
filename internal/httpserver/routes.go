package httpserver

import (
	"github.com/galaxy-empire-team/auth-api/internal/httpserver/authhandlers"
	"github.com/galaxy-empire-team/auth-api/internal/httpserver/sessionshandlers"
)

func (hs *HttpServer) RegisterRoutes(
	authService authhandlers.AuthService,
	sessionsService sessionshandlers.SessionsService,
) {
	hs.apiRouter.POST("/auth/user/register", authhandlers.Register(authService))
	hs.apiRouter.POST("/auth/user/login", authhandlers.Login(authService))
	hs.apiRouter.POST("/auth/user/delete", hs.authMiddleware, authhandlers.Delete(authService))

	hs.apiRouter.POST("/auth/token/refresh", authhandlers.Refresh(authService))

	hs.apiRouter.GET("/sessions/get", sessionshandlers.Get(sessionsService))
}
