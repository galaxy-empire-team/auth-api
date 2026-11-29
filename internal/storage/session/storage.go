package session

import (
	"github.com/galaxy-empire-team/auth-api/internal/db"
)

type SessionStorage struct {
	DB db.DB
}

func New(db db.DB) *SessionStorage {
	return &SessionStorage{
		DB: db,
	}
}
