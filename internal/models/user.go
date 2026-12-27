package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID         uuid.UUID
	Login      string
	LoginLower string
	Password   string
	DeletedAt  *time.Time
}
