package txmanager

import (
	"github.com/jackc/pgx/v5"

	tokenstorage "github.com/galaxy-empire-team/auth-api/internal/storage/token"
)

// I don't want to write boilerplate stuff, embed all storages ^_^.
type tokenStorageSet struct {
	*tokenstorage.TokenStorage
}

func newTokenStorageSet(tx pgx.Tx) tokenStorageSet {
	return tokenStorageSet{
		TokenStorage: tokenstorage.New(tx),
	}
}
