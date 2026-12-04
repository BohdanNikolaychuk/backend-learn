package auth_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_errors "github.com/BohdanNikolaychuk/backend-learn/internal/core/errors"
)

func (s *AuthService) LoginUser(
	ctx context.Context,
	email string,
	password string,
) (domain.Tokens, error) {
	email = domain.NormalizeEmail(email)

	user, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			// Constant-time: spend the same bcrypt time as a real Compare so a
			// missing email is indistinguishable from a wrong password by timing.
			_ = s.hasher.DummyCompare(password)
			return domain.Tokens{}, fmt.Errorf("login: %w", core_errors.ErrInvalidCredentials)
		}
		return domain.Tokens{}, fmt.Errorf("login: find user by email: %w", err)
	}

	if err := s.hasher.Compare(user.Password, password); err != nil {
		return domain.Tokens{}, fmt.Errorf("login: %w", core_errors.ErrInvalidCredentials)
	}

	access, err := s.accessIssuer.IssueAccess(user.ID)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("login: issue access token: %w", err)
	}

	raw, refresh, err := s.refreshIssuer.IssueRefresh()
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("login: issue refresh token: %w", err)
	}

	refresh.UserID = user.ID

	if _, err := s.refreshRepository.StoreRefreshToken(ctx, refresh); err != nil {
		return domain.Tokens{}, fmt.Errorf("login: store refresh token: %w", err)
	}

	return domain.Tokens{AccessToken: access, RefreshToken: raw}, nil
}
