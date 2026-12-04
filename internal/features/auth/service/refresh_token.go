package auth_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_errors "github.com/BohdanNikolaychuk/backend-learn/internal/core/errors"
)

func (s *AuthService) RefreshTokens(
	ctx context.Context,
	rawRefresh string,
) (domain.Tokens, error) {
	hash := s.refreshIssuer.Hash(rawRefresh)

	stored, err := s.refreshRepository.FindRefreshToken(ctx, hash)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.Tokens{}, fmt.Errorf("refresh: %w", core_errors.ErrInvalidCredentials)
		}
		return domain.Tokens{}, fmt.Errorf("refresh: find token: %w", err)
	}

	if time.Now().After(stored.ExpiresAt) {
		_ = s.refreshRepository.DeleteRefreshToken(ctx, hash)
		return domain.Tokens{}, fmt.Errorf("refresh: %w", core_errors.ErrInvalidCredentials)
	}

	access, err := s.accessIssuer.IssueAccess(stored.UserID)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("refresh: issue access token: %w", err)
	}

	raw, newRefresh, err := s.refreshIssuer.IssueRefresh()
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("refresh: issue refresh token: %w", err)
	}
	newRefresh.UserID = stored.UserID

	if _, err := s.refreshRepository.StoreRefreshToken(ctx, newRefresh); err != nil {
		return domain.Tokens{}, fmt.Errorf("refresh: store token: %w", err)
	}
	if err := s.refreshRepository.DeleteRefreshToken(ctx, hash); err != nil {
		return domain.Tokens{}, fmt.Errorf("refresh: revoke old token: %w", err)
	}

	return domain.Tokens{AccessToken: access, RefreshToken: raw}, nil
}
