package user

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *UserStorage) SoftDeleteUser(ctx context.Context, userID uuid.UUID) error {
	const softDeleteUserQuery = `
		UPDATE auth.users
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := s.DB.Exec(ctx, softDeleteUserQuery, userID)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
