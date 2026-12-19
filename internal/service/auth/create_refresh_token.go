package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

const (
	tokenLength = 32

	refreshTokenExpirationTime = 30 * 24 * time.Hour // 30 days
)

// createRefreshToken creates a new refresh token.
func (s *Service) createRefreshToken(userID uuid.UUID) (models.RefreshToken, error) {
	refreshToken, err := generateRandomBytes(tokenLength)
	if err != nil {
		return models.RefreshToken{}, fmt.Errorf("generateRandomBytes(): %w", err)
	}

	iatTime := time.Now().UTC()
	return models.RefreshToken{
		UserID:    userID,
		Token:     base64.URLEncoding.EncodeToString(refreshToken),
		TokenHash: getRefreshTokenHashFromBytes(refreshToken),
		ExpiresAt: iatTime.Add(refreshTokenExpirationTime),
		CreatedAt: iatTime,
	}, nil
}

// generateRefreshTokenHash generates a hash of the refresh token base64.
func getRefreshTokenHashFromBase64(base64Token string) ([]byte, error) {
	refreshToken, err := base64.URLEncoding.DecodeString(base64Token)
	if err != nil {
		return nil, fmt.Errorf("base64.URLEncoding.DecodeString(): %w", err)
	}

	return getRefreshTokenHashFromBytes(refreshToken), nil
}

// getRefreshTokenHashFromBytes generates a hash of the refresh token bytes.
func getRefreshTokenHashFromBytes(refreshToken []byte) []byte {
	tokenHash := sha256.Sum256(refreshToken)
	return tokenHash[:]
}
