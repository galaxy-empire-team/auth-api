package auth

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *Service) Login(ctx context.Context, login string, password string, audit models.Audit) (models.UserTokens, error) {
	user, err := s.userStorage.GetUserByLogin(ctx, login)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("userStorage.GetPassword(): %w", err)
	}

	if user.DeletedAt != nil {
		return models.UserTokens{}, models.ErrUserDeleted
	}

	if isValid, err := s.isPasswordValid(password, user.Password); !isValid {
		return models.UserTokens{}, fmt.Errorf("isPasswordValid(): %w: %w", err, models.ErrInvalidPassword)
	}

	accessToken, err := s.createAccessToken(user)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("createAccessToken(): %w", err)
	}

	refreshToken, err := s.createRefreshToken(user.ID)
	if err != nil {
		return models.UserTokens{}, fmt.Errorf("createRefreshToken(): %w", err)
	}

	res := models.UserTokens{
		AccessToken:  accessToken.AccessToken,
		RefreshToken: refreshToken.Token,
		ExpiredAt:    accessToken.ExpiresAt,
	}

	return res, s.txManager.ExecTx(ctx, func(ctx context.Context, storages TxStorages) error {
		err := storages.RevokeAllUserTokens(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("storages.RevokeAllUserTokens(): %w", err)
		}

		err = storages.SaveRefreshToken(ctx, refreshToken, audit)
		if err != nil {
			return fmt.Errorf("storages.SaveRefreshToken(): %w", err)
		}

		return nil
	})
}
