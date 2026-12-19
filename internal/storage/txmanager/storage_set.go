package txmanager

import (
	"github.com/jackc/pgx/v5"

	tokenstorage "github.com/galaxy-empire-team/auth-api/internal/storage/token"
	userstorage "github.com/galaxy-empire-team/auth-api/internal/storage/user"
)

// I don't want to write boilerplate stuff, embed all storages ^_^.
type storageSet struct {
	*userstorage.UserStorage
	*tokenstorage.TokenStorage
}

func newStorageSet(tx pgx.Tx) storageSet {
	return storageSet{
		UserStorage:  userstorage.New(tx),
		TokenStorage: tokenstorage.New(tx),
	}
}
