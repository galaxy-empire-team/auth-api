package sessionshandlers

import (
	"context"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

type SessionsService interface {
	Get(ctx context.Context) ([]models.Session, error)
}
