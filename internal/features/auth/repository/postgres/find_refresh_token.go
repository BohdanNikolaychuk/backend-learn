package auth_postgres_repository

import (
	"context"
	"fmt"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_postgres "github.com/BohdanNikolaychuk/backend-learn/internal/core/repository/postgres"
)

func (r *AuthRepository) FindRefreshToken(
	ctx context.Context,
	tokenHash string,
) (domain.RefreshToken, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())

	defer cancel()

	query := `SELECT id, user_id, token, expires_at, created_at
			FROM learn_backend.refresh_tokens
			WHERE token = $1`

	row := r.pool.QueryRow(ctx, query, tokenHash)

	var model RefreshTokenModel

	if err := row.Scan(
		&model.ID,
		&model.UserID,
		&model.TokenHash,
		&model.ExpiresAt,
		&model.CreatedAt,
	); err != nil {
		return domain.RefreshToken{}, fmt.Errorf("find refresh token: %w", core_postgres.MapError(err))
	}

	return domain.RefreshToken{
		ID:        model.ID,
		UserID:    model.UserID,
		TokenHash: model.TokenHash,
		ExpiresAt: model.ExpiresAt,
		CreatedAt: model.CreatedAt,
	}, nil
}
