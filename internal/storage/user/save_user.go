package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

const (
	uniqueLoginConstraint = "unique_login_lower"
)

func (s *UserStorage) SaveUser(ctx context.Context, user models.User) error {
	const saveUserQuery = `
		INSERT INTO auth.users (id, login, login_lower, password_hash)
		VALUES ($1, $2, $3, $4)
	`

	_, err := s.DB.Exec(ctx, saveUserQuery, user.ID, user.Login, user.LoginLower, user.Password)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == pgerrcode.UniqueViolation {
				if pgErr.ConstraintName == uniqueLoginConstraint {
					return fmt.Errorf("DB.Pool.Exec(): %w", models.ErrLoginAlreadyTaken)
				}

				return fmt.Errorf("DB.Pool.Exec(): %w", err)
			}
		}

		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
