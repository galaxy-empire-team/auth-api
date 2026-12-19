package authhandlers

import (
	"context"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

type AuthService interface {
	Register(ctx context.Context, login string, password string) error
	Login(ctx context.Context, login string, password string, audit models.Audit) (models.UserTokens, error)
	Refresh(ctx context.Context, token string, audit models.Audit) (models.UserTokens, error)
	Delete(ctx context.Context, userID uuid.UUID) error
}
