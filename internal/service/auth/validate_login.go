package auth

import (
	"github.com/galaxy-empire-team/auth-api/internal/models"
)

const (
	loginRegex = `^[a-zA-Z0-9_-]+$`

	minLoginLength = 3
	maxLoginLength = 12
)

func (s *Service) validateLogin(login string) error {
	if len(login) < minLoginLength {
		return models.ErrLoginTooShort
	}

	if len(login) > maxLoginLength {
		return models.ErrLoginTooLong
	}

	if !s.cfg.loginRegex.MatchString(login) {
		return models.ErrLoginInvalid
	}

	return nil
}
