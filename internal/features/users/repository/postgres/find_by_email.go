package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_postgres "github.com/BohdanNikolaychuk/backend-learn/internal/core/repository/postgres"
)

func (r *UsersRepository) FindByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())

	defer cancel()

	query := `SELECT id, version, email, password, full_name, created_at, updated_at, deleted_at
			FROM learn_backend.users
			WHERE email = $1 AND deleted_at IS NULL`

	row := r.pool.QueryRow(ctx, query, email)

	var userModel UserModel

	if err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.Email,
		&userModel.Password,
		&userModel.FullName,
		&userModel.CreatedAt,
		&userModel.UpdatedAt,
		&userModel.DeletedAt,
	); err != nil {
		return domain.User{}, fmt.Errorf("find user by email: %w", core_postgres.MapError(err))
	}

	return domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.Email,
		userModel.Password,
		userModel.FullName,
		userModel.CreatedAt,
		userModel.UpdatedAt,
		userModel.DeletedAt,
	), nil
}
