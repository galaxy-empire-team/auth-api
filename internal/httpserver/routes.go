package httpserver

import (
	"github.com/galaxy-empire-team/auth-api/internal/httpserver/authhandlers"
)

func (hs *HttpServer) RegisterRoutes(
	authService authhandlers.AuthService,
) {
	hs.apiRouter.POST("/auth/register", authhandlers.Register(authService))
	hs.apiRouter.POST("/auth/login", authhandlers.Login(authService))
	hs.apiRouter.POST("/auth/refresh", authhandlers.Refresh(authService))
}
