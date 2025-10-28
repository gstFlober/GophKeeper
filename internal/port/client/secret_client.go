package client

import (
	"context"
	"gophKeeper/internal/domain"
)

type SecretClient interface {
	CreateSecret(ctx context.Context, token string, secretType domain.SecretType, data interface{}, meta, encryptionKey string) (*domain.Secret, error)
	GetSecret(ctx context.Context, token, secretID, encryptionKey string) (*domain.Secret, interface{}, error)
	ListSecrets(ctx context.Context, token string) ([]*domain.Secret, error)
	UpdateSecret(ctx context.Context, token string, secret *domain.Secret, data interface{}, encryptionKey string) error
	DeleteSecret(ctx context.Context, token, secretID string) error
}
