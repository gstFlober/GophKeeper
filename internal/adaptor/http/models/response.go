package models

import (
	"gophKeeper/internal/domain"
	"time"
)

// AuthResponse represents the response structure for authentication operations (login/register)
type AuthResponse struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

// SecretResponse represents the response structure for secret operations
type SecretResponse struct {
	ID        string            `json:"id"`
	Type      domain.SecretType `json:"type"`
	Data      interface{}       `json:"data"`
	Meta      string            `json:"meta"`
	Version   int               `json:"version"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// ErrorResponse represents the standard error response structure for API errors
type ErrorResponse struct {
	Error string `json:"error"`
}

// ListSecretsResponse represents the response structure for listing multiple secrets
type ListSecretsResponse struct {
	Secrets []*domain.Secret `json:"secrets"`
}
