package models

import "gophKeeper/internal/domain"

// RegisterRequest represents the request structure for user registration
type RegisterRequest struct {
	Login    string `json:"login" validate:"required,min=3"`
	Password string `json:"password" validate:"required,min=6"`
}

// LoginRequest represents the request structure for user authentication
type LoginRequest struct {
	Login    string `json:"login" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// CreateSecretRequest represents the request structure for creating a new secret
type CreateSecretRequest struct {
	Type domain.SecretType `json:"type" validate:"required"`
	Data interface{}       `json:"data" validate:"required"`
	Meta string            `json:"meta"`
}

// UpdateSecretRequest represents the request structure for updating an existing secret
type UpdateSecretRequest struct {
	Type domain.SecretType `json:"type"`
	Data interface{}       `json:"data"`
	Meta string            `json:"meta"`
}
