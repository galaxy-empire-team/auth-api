package sessions

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *Service) Get(ctx context.Context) ([]models.Session, error) {
	sessions, err := s.sessionStorage.GetSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionStorage.GetSessions(): %w", err)
	}

	return sessions, nil
}
