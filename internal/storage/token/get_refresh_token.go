package token

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *TokenStorage) GetRefreshToken(ctx context.Context, tokenHash []byte) (models.RefreshToken, error) {
	const getRefreshTokenQuery = `
		SELECT 
			user_id, 
			token_hash, 
			expires_at, 
			created_at,
			revoked_at,
			used_at
		FROM auth.refresh_tokens
		WHERE token_hash = $1;
	`

	var (
		refreshToken models.RefreshToken
	)

	err := s.DB.QueryRow(ctx, getRefreshTokenQuery, tokenHash).Scan(
		&refreshToken.UserID,
		&refreshToken.TokenHash,
		&refreshToken.ExpiresAt,
		&refreshToken.CreatedAt,
		&refreshToken.RevokedAt,
		&refreshToken.UsedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.RefreshToken{}, models.ErrRefreshTokenNotFound
		}

		return models.RefreshToken{}, fmt.Errorf("DB.QueryRow(): %w", err)
	}

	return refreshToken, nil
}
