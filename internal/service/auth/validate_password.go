package auth

import (
	"github.com/galaxy-empire-team/auth-api/internal/models"
)

const (
	minPasswordLength = 6
	maxPasswordLength = 64
)

func validatePassword(password string) error {
	if len([]rune(password)) < minPasswordLength {
		return models.ErrPasswordTooShort
	}

	if len([]rune(password)) > maxPasswordLength {
		return models.ErrPasswordTooLong
	}

	return nil
}
