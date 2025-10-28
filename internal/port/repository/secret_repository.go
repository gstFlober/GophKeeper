package repository

import (
	"context"
	"gophKeeper/internal/domain"
)

type SecretRepository interface {
	Create(ctx context.Context, secret *domain.Secret) error
	FindByUserID(ctx context.Context, userID string) ([]*domain.Secret, error)
	Update(ctx context.Context, secret *domain.Secret) error
	Delete(ctx context.Context, secretID, userID string) error
	FindByIDAndUserID(ctx context.Context, id, userID string) (*domain.Secret, error)
}
