package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *Service) Register(ctx context.Context, login string, password string) error {
	if err := s.validateLogin(login); err != nil {
		return fmt.Errorf("validateLogin(): %w", err)
	}

	if err := validatePassword(password); err != nil {
		return fmt.Errorf("validatePassword(): %w", err)
	}

	userID, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("uuid.NewV7(): %w", err)
	}

	encodedHash, err := s.generateDBPasswordHash(password)
	if err != nil {
		return fmt.Errorf("generateDBPasswordHash(): %w", err)
	}

	user := models.User{
		ID:         userID,
		Login:      login,
		LoginLower: strings.ToLower(login),
		Password:   encodedHash,
	}

	err = s.userStorage.SaveUser(ctx, user)
	if err != nil {
		return fmt.Errorf("userStorage.Save(): %w", err)
	}

	return nil
}
