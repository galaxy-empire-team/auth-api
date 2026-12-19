package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *Service) Delete(ctx context.Context, userID uuid.UUID) error {
	user, err := s.userStorage.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("userStorage.GetUserByID(): %w", err)
	}

	if user.DeletedAt != nil {
		return models.ErrUserDeleted
	}

	return s.txManager.ExecTx(ctx, func(ctx context.Context, storages TxStorages) error {
		err := storages.SoftDeleteUser(ctx, userID)
		if err != nil {
			return fmt.Errorf("storages.SoftDeleteUser(): %w", err)
		}

		err = storages.RevokeAllUserTokens(ctx, userID)
		if err != nil {
			return fmt.Errorf("storages.RevokeAllUserTokens(): %w", err)
		}

		return nil
	})
}
