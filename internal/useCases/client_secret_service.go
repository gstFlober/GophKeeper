package useCases

import (
	"context"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/client"
)

type ClientSecretService struct {
	secretClient client.SecretClient
}

func NewClientSecretService(secretClient client.SecretClient) *ClientSecretService {
	return &ClientSecretService{
		secretClient: secretClient,
	}
}

func (s *ClientSecretService) CreateSecret(ctx context.Context, token string, secretType domain.SecretType, data interface{}, meta, encryptionKey string) (*domain.Secret, error) {
	return s.secretClient.CreateSecret(ctx, token, secretType, data, meta, encryptionKey)
}

func (s *ClientSecretService) GetSecret(ctx context.Context, token, secretID, encryptionKey string) (*domain.Secret, interface{}, error) {
	return s.secretClient.GetSecret(ctx, token, secretID, encryptionKey)
}

func (s *ClientSecretService) ListSecrets(ctx context.Context, token string) ([]*domain.Secret, error) {
	return s.secretClient.ListSecrets(ctx, token)
}

func (s *ClientSecretService) UpdateSecret(ctx context.Context, token string, secret *domain.Secret, data interface{}, encryptionKey string) error {
	return s.secretClient.UpdateSecret(ctx, token, secret, data, encryptionKey)
}

func (s *ClientSecretService) DeleteSecret(ctx context.Context, token, secretID string) error {
	return s.secretClient.DeleteSecret(ctx, token, secretID)
}
