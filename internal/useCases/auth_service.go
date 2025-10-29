package useCases

import (
	"context"
	"github.com/google/uuid"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/auth"
	"gophKeeper/internal/port/crypto"
	"gophKeeper/internal/port/repository"
)

type AuthService struct {
	userRepo       repository.UserRepository
	passwordHasher crypto.PasswordHasher
	tokenManager   auth.TokenManager
}

func NewAuthService(userRepo repository.UserRepository,
	passwordHasher crypto.PasswordHasher,
	tokenManager auth.TokenManager) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		passwordHasher: passwordHasher,
		tokenManager:   tokenManager,
	}
}

func (s *AuthService) Register(ctx context.Context, login, password string) (*domain.User, string, error) {
	existing, _ := s.userRepo.FindByLogin(ctx, login)
	if existing != nil {
		return nil, "", domain.ErrUserAlreadyExists
	}

	hashedPassword, err := s.passwordHasher.Hash(password)
	if err != nil {
		return nil, "", err
	}

	userID := generateID()
	user := domain.NewUser(userID, login, hashedPassword)
	if err := user.Validate(); err != nil {
		return nil, "", err
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, "", err
	}

	token, err := s.tokenManager.GenerateToken(user.ID)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *AuthService) Login(ctx context.Context, login, password string) (*domain.User, string, error) {
	user, err := s.userRepo.FindByLogin(ctx, login)
	if err != nil {
		return nil, "", domain.ErrInvalidCredentials
	}

	if !s.passwordHasher.Verify(password, user.PasswordHash) {
		return nil, "", domain.ErrInvalidCredentials
	}

	token, err := s.tokenManager.GenerateToken(user.ID)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
func (s *AuthService) ValidateToken(token string) (string, error) {
	return s.tokenManager.ValidateToken(token)
}
func generateID() string {
	return uuid.NewString()
}
