package models

import (
	"time"
)

type UserTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiredAt    time.Time
}
