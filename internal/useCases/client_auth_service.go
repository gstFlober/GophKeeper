package useCases

import (
	"context"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/client"
)

type ClientAuthService struct {
	authClient client.AuthClient
}

func NewClientAuthService(authClient client.AuthClient) *ClientAuthService {
	return &ClientAuthService{
		authClient: authClient,
	}
}

func (s *ClientAuthService) Register(ctx context.Context, login, password string) (*domain.User, string, error) {
	return s.authClient.Register(ctx, login, password)
}

func (s *ClientAuthService) Login(ctx context.Context, login, password string) (*domain.User, string, error) {
	return s.authClient.Login(ctx, login, password)
}
