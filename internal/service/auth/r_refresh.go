package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

const (
	refreshTokenCost     = 1
	refreshTokenCacheTTL = 1 * time.Minute
)

func (s *Service) Refresh(ctx context.Context, tokenBase64 string, audit models.Audit) (models.UserTokens, error) {
	tokenHash, err := getRefreshTokenHashFromBase64(tokenBase64)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("getRefreshTokenHashFromBase64(): %w", err)
	}

	fmt.Println(tokenBase64)

	tokenCacheKey := string(tokenHash)
	// TODO: revrite cache if I will use more than one service instance
	userTokens, ok := s.refreshTokenCache.Get(tokenCacheKey)
	if ok {
		return userTokens, nil
	}

	refreshToken, err := s.tokenStorage.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("tokenStorage.GetRefreshToken(): %w", err)
	}

	if refreshToken.RevokedAt != nil {
		return models.UserTokens{}, models.ErrRefreshTokenRevoked
	}

	if refreshToken.UsedAt != nil {
		return models.UserTokens{}, models.ErrRefreshTokenUsed
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		return models.UserTokens{}, models.ErrRefreshTokenExpired
	}

	user, err := s.userStorage.GetUserByID(ctx, refreshToken.UserID)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("userStorage.GetUserByID(): %w", err)
	}

	newAccessToken, err := s.createAccessToken(user)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("createAccessToken(): %w", err)
	}

	newRefreshToken, err := s.createRefreshToken(user.ID)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("createRefreshToken(): %w", err)
	}

	now := time.Now()
	refreshToken.UsedAt = &now

	err = s.txManager.ExecTokenTx(ctx, func(ctx context.Context, storages TxStorages) error {
		err := storages.UpdateRefreshToken(ctx, refreshToken)
		if err != nil {
			return fmt.Errorf("storages.UpdateRefreshToken(): %w", err)
		}

		err = storages.SaveRefreshToken(ctx, newRefreshToken, audit)
		if err != nil {
			return fmt.Errorf("storages.SaveRefreshToken(): %w", err)
		}

		return nil
	})
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("txManager.ExecTokenTx(): %w", err)
	}

	fmt.Println(newRefreshToken.Token)

	s.refreshTokenCache.SetWithTTL(tokenCacheKey, models.UserTokens{
		AccessToken:  newAccessToken.AccessToken,
		RefreshToken: newRefreshToken.Token,
		ExpiredAt:    newAccessToken.ExpiresAt,
	}, refreshTokenCost, refreshTokenCacheTTL)

	return models.UserTokens{
		AccessToken:  newAccessToken.AccessToken,
		RefreshToken: newRefreshToken.Token,
		ExpiredAt:    newAccessToken.ExpiresAt,
	}, nil
}
