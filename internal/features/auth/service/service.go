package auth_service

import (
	"context"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
)

type AuthService struct {
	authRepository AuthRepository
	hasher         PasswordHasher
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
}

type AuthRepository interface {
	RegisterUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
}

func NewAuthService(authRepository AuthRepository, hasher PasswordHasher) *AuthService {
	return &AuthService{
		authRepository: authRepository,
		hasher:         hasher,
	}
}
