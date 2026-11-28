package models

import (
	"time"
)

type AccessToken struct {
	AccessToken string
	ExpiresAt   time.Time
}
