package models

import "errors"

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserDeleted       = errors.New("user is deleted")
	ErrLoginAlreadyTaken = errors.New("login already taken")
	ErrInvalidPassword   = errors.New("invalid password")

	// validation errors.
	ErrLoginTooShort    = errors.New("login must be at least 3 characters long")
	ErrLoginTooLong     = errors.New("login must be less than 32 characters long")
	ErrLoginInvalid     = errors.New("login must contain only English letters, digits, '_' or '-' characters")
	ErrPasswordTooShort = errors.New("password must be at least 6 characters long")
	ErrPasswordTooLong  = errors.New("password must be less than 64 characters long")

	// refresh token errors.
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenRevoked  = errors.New("refresh token is revoked")
	ErrRefreshTokenUsed     = errors.New("refresh token is used")
	ErrRefreshTokenExpired  = errors.New("refresh token is expired")
)
