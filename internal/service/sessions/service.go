package sessions

import (
	"context"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

type sessionStorage interface {
	GetSessions(ctx context.Context) ([]models.Session, error)
}

type Service struct {
	sessionStorage sessionStorage
}

func New(sessionStorage sessionStorage) *Service {
	return &Service{
		sessionStorage: sessionStorage,
	}
}
