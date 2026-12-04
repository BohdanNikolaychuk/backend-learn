package auth_postgres_repository

import (
	"context"
	"fmt"

	core_postgres "github.com/BohdanNikolaychuk/backend-learn/internal/core/repository/postgres"
)

func (r *AuthRepository) DeleteRefreshToken(
	ctx context.Context,
	tokenHash string,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())

	defer cancel()

	query := `DELETE FROM learn_backend.refresh_tokens WHERE token = $1`

	if _, err := r.pool.Exec(ctx, query, tokenHash); err != nil {
		return fmt.Errorf("delete refresh token: %w", core_postgres.MapError(err))
	}

	return nil
}
