package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *UserStorage) GetUserByID(ctx context.Context, userID uuid.UUID) (models.User, error) {
	const getUserByIDQuery = `
		SELECT 
			id,
			login,
			password_hash,
			deleted_at
		FROM auth.users WHERE id = $1
	`

	var user models.User

	err := s.DB.QueryRow(ctx, getUserByIDQuery, userID).Scan(
		&user.ID,
		&user.Login,
		&user.Password,
		&user.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, models.ErrUserNotFound
		}

		return models.User{}, fmt.Errorf("DB.QueryRow(): %w", err)
	}

	return user, nil
}
