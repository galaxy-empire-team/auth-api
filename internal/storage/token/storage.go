package token

import (
	"github.com/galaxy-empire-team/auth-api/internal/db"
)

type TokenStorage struct {
	DB db.DB
}

func New(db db.DB) *TokenStorage {
	return &TokenStorage{
		DB: db,
	}
}
