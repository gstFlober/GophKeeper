package client

import (
	"context"
	"gophKeeper/internal/domain"
)

type AuthClient interface {
	Register(ctx context.Context, login, password string) (*domain.User, string, error)
	Login(ctx context.Context, login, password string) (*domain.User, string, error)
	ValidateToken(ctx context.Context, token string) (string, error)
}
