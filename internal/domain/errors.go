package domain

import "errors"

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSecretData  = errors.New("invalid secret data")
	ErrSecretNotFound     = errors.New("secret not found")
	ErrUnauthorized       = errors.New("unauthorized access")
)
