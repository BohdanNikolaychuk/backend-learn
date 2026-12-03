package auth_postgres_repository

import (
	"context"
	"fmt"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_postgres "github.com/BohdanNikolaychuk/backend-learn/internal/core/repository/postgres"
)

func (r *AuthRepository) StoreRefreshToken(
	ctx context.Context,
	token domain.RefreshToken,
) (domain.RefreshToken, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())

	defer cancel()

	// column "token" stores the hash of the refresh token, never the raw value
	query := `INSERT INTO learn_backend.refresh_tokens (user_id, token, expires_at)
			VALUES ($1, $2, $3)
			RETURNING id, user_id, token, expires_at, created_at`

	row := r.pool.QueryRow(ctx, query, token.UserID, token.TokenHash, token.ExpiresAt)

	var model RefreshTokenModel

	if err := row.Scan(
		&model.ID,
		&model.UserID,
		&model.TokenHash,
		&model.ExpiresAt,
		&model.CreatedAt,
	); err != nil {
		return domain.RefreshToken{}, fmt.Errorf("store refresh token: %w", core_postgres.MapError(err))
	}

	return domain.RefreshToken{
		ID:        model.ID,
		UserID:    model.UserID,
		TokenHash: model.TokenHash,
		ExpiresAt: model.ExpiresAt,
		CreatedAt: model.CreatedAt,
	}, nil
}
