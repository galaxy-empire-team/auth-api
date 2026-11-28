package auth

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

const (
	passwordHashFormat = "$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s"
)

// generateDBPasswordHash generates a salt and password hash using argon2.
// Returns the encoded hash in the format $argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s.
func (s *Service) generateDBPasswordHash(password string) (encodedDBHash string, err error) {
	salt, err := generateRandomBytes(s.cfg.saltLength)
	if err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, s.cfg.iterations, s.cfg.memory, s.cfg.parallelism, s.cfg.keyLength)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedDBHash = fmt.Sprintf(
		passwordHashFormat,
		argon2.Version,
		s.cfg.memory,
		s.cfg.iterations,
		s.cfg.parallelism,
		b64Salt,
		b64Hash,
	)

	return encodedDBHash, nil
}
