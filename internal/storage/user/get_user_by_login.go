package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *UserStorage) GetUserByLogin(ctx context.Context, login string) (models.User, error) {
	const getUserLoginQuery = `
		SELECT 
			id,
			login,
			password_hash,
			deleted_at
		FROM auth.users WHERE login = $1
	`

	var user models.User

	err := s.DB.QueryRow(ctx, getUserLoginQuery, login).Scan(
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
