package token

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *TokenStorage) SaveRefreshToken(ctx context.Context, refreshToken models.RefreshToken, audit models.Audit) error {
	const saveRefreshTokenQuery = `
		INSERT INTO auth.refresh_tokens (
			user_id, 
			token_hash,
			expires_at,
			created_at,
			ip_address,
			user_agent
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6
		);
	`

	_, err := s.DB.Exec(
		ctx, saveRefreshTokenQuery,
		refreshToken.UserID,
		refreshToken.TokenHash,
		refreshToken.ExpiresAt,
		refreshToken.CreatedAt,
		audit.IPAddress,
		audit.UserAgent,
	)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
