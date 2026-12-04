package auth_service

import (
	"context"
	"fmt"
)

func (s *AuthService) Logout(ctx context.Context, rawRefresh string) error {
	hash := s.refreshIssuer.Hash(rawRefresh)

	if err := s.refreshRepository.DeleteRefreshToken(ctx, hash); err != nil {
		return fmt.Errorf("logout: %w", err)
	}

	return nil
}
