package auth

type TokenManager interface {
	GenerateToken(userID string) (string, error)
	ValidateToken(token string) (string, error)
	ParseToken(token string) (string, error)
}
