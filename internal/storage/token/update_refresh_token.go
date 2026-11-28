package token

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *TokenStorage) UpdateRefreshToken(ctx context.Context, token models.RefreshToken) error {
	const updateRefreshTokenQuery = `
		UPDATE auth.refresh_tokens SET 
			revoked_at = $1,
			used_at = $2
		WHERE token_hash = $3;
	`

	_, err := s.DB.Exec(ctx, updateRefreshTokenQuery, token.RevokedAt, token.UsedAt, token.TokenHash)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
