package auth

import (
	"encoding/base64"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/crypto/argon2"
)

type hashInfo struct {
	params params
	salt   []byte
	hash   []byte
}

type params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  uint32
	keyLength   uint32
}

// isPasswordValid reports whether the plaintext password matches
// the password hash stored in the database.
func (s *Service) isPasswordValid(password string, storedPassword string) (bool, error) {
	hashInfo, err := decodePasswordHash(storedPassword)
	if err != nil {
		return false, fmt.Errorf("decodePasswordHash(): %w", err)
	}

	rawPasswordHash := argon2.IDKey(
		[]byte(password),
		hashInfo.salt,
		hashInfo.params.iterations,
		hashInfo.params.memory,
		hashInfo.params.parallelism,
		hashInfo.params.keyLength,
	)

	return slices.Equal(rawPasswordHash, hashInfo.hash), nil
}

func decodePasswordHash(storedPassword string) (hashInfo, error) {
	const (
		versionIndex     = 2
		memoryIndex      = 3
		iterationsIndex  = 4
		parallelismIndex = 5
		saltIndex        = 4
		hashIndex        = 5
		totalParts       = 6
	)

	vals := strings.Split(storedPassword, "$")
	if len(vals) != totalParts {
		return hashInfo{}, ErrInvalidDBHash
	}

	var version int

	_, err := fmt.Sscanf(vals[versionIndex], "v=%d", &version)
	if err != nil {
		return hashInfo{}, fmt.Errorf("fmt.Sscanf(): %w", err)
	}

	if version != argon2.Version {
		return hashInfo{}, ErrIncompatibleVersion
	}

	p := params{}

	_, err = fmt.Sscanf(vals[memoryIndex], "m=%d,t=%d,p=%d", &p.memory, &p.iterations, &p.parallelism)
	if err != nil {
		return hashInfo{}, fmt.Errorf("fmt.Sscanf(): %w", err)
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(vals[saltIndex])
	if err != nil {
		return hashInfo{}, fmt.Errorf("base64.RawStdEncoding.Strict().DecodeString(): %w", err)
	}

	p.saltLength = uint32(len(salt))

	hash, err := base64.RawStdEncoding.Strict().DecodeString(vals[hashIndex])
	if err != nil {
		return hashInfo{}, fmt.Errorf("base64.RawStdEncoding.Strict().DecodeString(): %w", err)
	}

	p.keyLength = uint32(len(hash))

	return hashInfo{
		params: p,
		salt:   salt,
		hash:   hash,
	}, nil
}
