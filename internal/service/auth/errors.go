package auth

import (
	"errors"
)

var (
	ErrInvalidLimit        = errors.New("limit is not valid")
	ErrIncompatibleVersion = errors.New("incompatible version")
	ErrInvalidPassword     = errors.New("invalid password")
	ErrInvalidDBHash       = errors.New("invalid db hash")
)
