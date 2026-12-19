package auth

import (
	"context"
	"fmt"
	"regexp"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/google/uuid"

	"github.com/galaxy-empire-team/auth-api/internal/config"
	"github.com/galaxy-empire-team/auth-api/internal/models"
)

type userStorage interface {
	SaveUser(ctx context.Context, user models.User) error
	GetUserByLogin(ctx context.Context, login string) (models.User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (models.User, error)
}

type tokenStorage interface {
	GetRefreshToken(ctx context.Context, tokenHash []byte) (models.RefreshToken, error)
}

// Separate storage methods that execute inside a transaction.
type TxStorages interface {
	SoftDeleteUser(ctx context.Context, userID uuid.UUID) error
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
	SaveRefreshToken(ctx context.Context, refreshToken models.RefreshToken, audit models.Audit) error
	UpdateRefreshToken(ctx context.Context, token models.RefreshToken) error
}

type txManager interface {
	ExecTx(ctx context.Context, fn func(ctx context.Context, storages TxStorages) error) error
}

type cfg struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  uint32
	keyLength   uint32

	loginRegex *regexp.Regexp

	privateKey string
}

type Service struct {
	cfg cfg

	txManager    txManager
	userStorage  userStorage
	tokenStorage tokenStorage

	refreshTokenCache *ristretto.Cache[string, models.UserTokens]
}

func New(c config.Cypher, txManager txManager, userStorage userStorage, tokenStorage tokenStorage) (*Service, error) {
	refreshTokenCache, err := ristretto.NewCache(&ristretto.Config[string, models.UserTokens]{
		NumCounters: 100_000,
		MaxCost:     1_000_000, // 1MB. Evict by TTL only
		BufferItems: 64,
	})
	if err != nil {
		return nil, fmt.Errorf("ristretto.NewCache(): %w", err)
	}

	return &Service{
		cfg: cfg{
			memory:      c.Memory,
			iterations:  c.Iterations,
			parallelism: c.Parallelism,
			saltLength:  c.SaltLength,
			keyLength:   c.KeyLength,
			loginRegex:  regexp.MustCompile(loginRegex),
			privateKey:  c.PrivateKey,
		},
		txManager:         txManager,
		userStorage:       userStorage,
		tokenStorage:      tokenStorage,
		refreshTokenCache: refreshTokenCache,
	}, nil
}
