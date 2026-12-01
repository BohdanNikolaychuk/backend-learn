package auth_service

import (
	"context"
	"fmt"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
)

func (s *AuthService) RegisterUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	hashed, err := s.hasher.Hash(user.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	user.Password = hashed

	user, err = s.authRepository.RegisterUser(ctx, user)

	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil

}
