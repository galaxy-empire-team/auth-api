package token

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *TokenStorage) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	const revokeRefreshTokensQuery = `
		UPDATE auth.refresh_tokens SET revoked_at = NOW() 
		WHERE user_id = $1 AND revoked_at IS NULL AND used_at IS NULL;
	`

	_, err := s.DB.Exec(ctx, revokeRefreshTokensQuery, userID)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
