package useCases

import (
	"context"
	"encoding/json"
	"fmt"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/crypto"
	"gophKeeper/internal/port/repository"
	"time"
)

// SecretService provides business logic for secret management operations
type SecretService struct {
	secretRepo    repository.SecretRepository
	dataEncryptor crypto.DataEncryptor
}

// NewSecretService creates a new instance of SecretService
func NewSecretService(secretRepo repository.SecretRepository, dataEncryptor crypto.DataEncryptor) *SecretService {
	return &SecretService{
		secretRepo:    secretRepo,
		dataEncryptor: dataEncryptor,
	}
}

// CreateSecret creates a new secret for the specified user
func (s *SecretService) CreateSecret(
	ctx context.Context,
	userID string,
	secretType domain.SecretType,
	data interface{},
	meta string,
	encryptionKey string,
) (*domain.Secret, error) {

	// Validate secret type
	if secretType < domain.LoginPassword || secretType > domain.BinaryData {
		return nil, fmt.Errorf("%w: invalid secret type %v", domain.ErrInvalidSecretData, secretType)
	}

	var jsonData []byte
	var err error

	switch secretType {
	case domain.LoginPassword:
		jsonData, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to marshal data: %v", domain.ErrInvalidSecretData, err)
		}

		if err := domain.ValidateData(secretType, jsonData); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrInvalidSecretData, err)
		}

	case domain.BankCard:
		jsonData, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to marshal data: %v", domain.ErrInvalidSecretData, err)
		}
		if err := domain.ValidateData(secretType, jsonData); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrInvalidSecretData, err)
		}

	case domain.TextData:
		jsonData, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to marshal data: %v", domain.ErrInvalidSecretData, err)
		}

		if err := domain.ValidateData(secretType, jsonData); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrInvalidSecretData, err)
		}

	case domain.BinaryData:
		if strData, ok := data.(string); ok {
			jsonData = []byte(strData)
		} else {
			jsonData, err = json.Marshal(data)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: failed to marshal data: %v", domain.ErrInvalidSecretData, err)
		}

		if err := domain.ValidateData(secretType, jsonData); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrInvalidSecretData, err)
		}

	default:
		return nil, fmt.Errorf("%w: unsupported secret type", domain.ErrInvalidSecretData)
	}

	encryptedData, err := s.dataEncryptor.Encrypt(jsonData, []byte(encryptionKey))
	if err != nil {
		return nil, fmt.Errorf("encryption failed: %w", err)
	}

	secret := domain.NewSecret(generateID(), userID, secretType, encryptedData, meta)

	if err := secret.Validate(); err != nil {
		return nil, fmt.Errorf("secret validation failed: %w", err)
	}

	if err := s.secretRepo.Create(ctx, secret); err != nil {
		return nil, err
	}

	return secret, nil
}

// GetSecret retrieves and decrypts a secret for the specified user
func (s *SecretService) GetSecret(
	ctx context.Context,
	secretID string,
	userID string,
	encryptionKey string,
) (*domain.Secret, interface{}, error) {
	secret, err := s.secretRepo.FindByIDAndUserID(ctx, secretID, userID)
	if err != nil {
		return nil, nil, err
	}

	decryptedData, err := s.dataEncryptor.Decrypt(secret.Data, []byte(encryptionKey))
	if err != nil {
		return nil, nil, fmt.Errorf("decryption failed: %w", err)
	}

	var data interface{}

	switch secret.Type {
	case domain.LoginPassword:

		data = &domain.LoginPasswordData{}
		if err := json.Unmarshal(decryptedData, data); err != nil {

			return nil, nil, domain.ErrInvalidSecretData
		}

	case domain.TextData:
		var text string
		if err := json.Unmarshal(decryptedData, &text); err != nil {
			return nil, nil, domain.ErrInvalidSecretData
		}
		data = text

	case domain.BinaryData:
		data = decryptedData

	case domain.BankCard:
		data = &domain.BankCardData{}
		if err := json.Unmarshal(decryptedData, data); err != nil {

			return nil, nil, domain.ErrInvalidSecretData
		}

	default:

		return nil, nil, domain.ErrInvalidSecretData
	}

	return secret, data, nil
}

// ListSecrets retrieves all secrets for the specified user
func (s *SecretService) ListSecrets(ctx context.Context, userID string) ([]*domain.Secret, error) {
	secrets, err := s.secretRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return secrets, nil
}

// UpdateSecret updates an existing secret with new data and metadata
func (s *SecretService) UpdateSecret(
	ctx context.Context,
	secret *domain.Secret,
	data interface{},
	meta string,
	encryptionKey string,
) error {
	jsonData, err := json.Marshal(data)
	if err != nil {

		return err
	}

	encryptedData, err := s.dataEncryptor.Encrypt(jsonData, []byte(encryptionKey))
	if err != nil {
		return err
	}

	secret.Data = encryptedData
	if meta != "" {
		secret.Meta = meta
	}
	secret.UpdatedAt = time.Now()

	if err := s.secretRepo.Update(ctx, secret); err != nil {

		return err
	}
	return nil
}

// DeleteSecret removes a secret for the specified user
func (s *SecretService) DeleteSecret(ctx context.Context, secretID, userID string) error {
	err := s.secretRepo.Delete(ctx, secretID, userID)
	if err != nil {
		return err
	}

	return nil
}
