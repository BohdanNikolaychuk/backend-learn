package auth_service

import (
	"context"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
)

type AuthService struct {
	userRepository    UserRepository
	hasher            PasswordHasher
	accessIssuer      AccessIssuer
	refreshIssuer     RefreshIssuer
	refreshRepository RefreshTokenRepository
}

type AccessIssuer interface {
	IssueAccess(userID string) (string, error)
}

type RefreshIssuer interface {
	IssueRefresh() (string, domain.RefreshToken, error)
	Hash(raw string) string
}

type RefreshTokenRepository interface {
	StoreRefreshToken(
		ctx context.Context,
		token domain.RefreshToken,
	) (domain.RefreshToken, error)

	FindRefreshToken(
		ctx context.Context,
		tokenHash string,
	) (domain.RefreshToken, error)

	DeleteRefreshToken(
		ctx context.Context,
		tokenHash string,
	) error
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
	DummyCompare(plain string) error
}

type UserRepository interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	FindByEmail(
		ctx context.Context,
		email string,
	) (domain.User, error)
}

func NewAuthService(
	userRepository UserRepository,
	hasher PasswordHasher,
	accessIssuer AccessIssuer,
	refreshIssuer RefreshIssuer,
	refreshRepository RefreshTokenRepository,
) *AuthService {
	return &AuthService{
		userRepository:    userRepository,
		hasher:            hasher,
		accessIssuer:      accessIssuer,
		refreshIssuer:     refreshIssuer,
		refreshRepository: refreshRepository,
	}
}
