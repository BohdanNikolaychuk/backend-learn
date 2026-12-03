package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_postgres "github.com/BohdanNikolaychuk/backend-learn/internal/core/repository/postgres"
)

func (r *UsersRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())

	defer cancel()

	query := `INSERT INTO learn_backend.users (email, password, full_name)
			VALUES ($1, $2, $3)
			RETURNING id, version, email, full_name, created_at, updated_at, deleted_at`

	row := r.pool.QueryRow(ctx, query, user.Email, user.Password, user.FullName)

	var userModel UserModel

	if err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.Email,
		&userModel.FullName,
		&userModel.CreatedAt,
		&userModel.UpdatedAt,
		&userModel.DeletedAt,
	); err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", core_postgres.MapError(err))
	}

	return domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.Email,
		user.Password,
		userModel.FullName,
		userModel.CreatedAt,
		userModel.UpdatedAt,
		userModel.DeletedAt,
	), nil
}
