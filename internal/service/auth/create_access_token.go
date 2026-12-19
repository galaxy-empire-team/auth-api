package auth

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

const (
	issuer         = "auth-api"
	expirationTime = 30 * time.Minute
)

// createAccessToken creates a new access token for the given user ID.
func (s *Service) createAccessToken(user models.User) (models.AccessToken, error) {
	iatTime := time.Now().UTC()
	expTime := iatTime.Add(expirationTime)

	// The subl field is necessary because I want to register users within sessions
	// without calling the auth-api and keep things simple for now
	claims := jwt.MapClaims{
		"sub":  user.ID,
		"subl": user.Login,
		"iss":  issuer,
		"iat":  iatTime.Unix(),
		"exp":  expTime.Unix(),
	}

	pemPrivateKey, err := base64.StdEncoding.DecodeString(s.cfg.privateKey)
	if err != nil {
		return models.AccessToken{}, fmt.Errorf("base64.StdEncoding.DecodeString(): %w", err)
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(pemPrivateKey)
	if err != nil {
		return models.AccessToken{}, fmt.Errorf("jwt.ParseRSAPrivateKeyFromPEM(): %w", err)
	}

	tokenString, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(privateKey)
	if err != nil {
		return models.AccessToken{}, fmt.Errorf("jwt.NewWithClaims().SignedString(): %w", err)
	}

	return models.AccessToken{
		AccessToken: tokenString,
		ExpiresAt:   expTime,
	}, nil
}
