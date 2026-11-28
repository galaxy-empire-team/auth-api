package user

import (
	"github.com/galaxy-empire-team/auth-api/internal/db"
)

type UserStorage struct {
	DB db.DB
}

func New(db db.DB) *UserStorage {
	return &UserStorage{
		DB: db,
	}
}
