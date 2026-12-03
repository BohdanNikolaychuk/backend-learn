package core_postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	core_errors "github.com/BohdanNikolaychuk/backend-learn/internal/core/errors"
)

// todo - how to better do this code

// unique_violation — https://www.postgresql.org/docs/current/errcodes-appendix.html
const uniqueViolationCode = "23505"

// MapError translates a Postgres driver error into a domain-level sentinel.
// Non-pg or unmapped errors are returned unchanged.
func MapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return core_errors.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case uniqueViolationCode:
			return core_errors.ErrAlreadyExists
		}
	}

	return err
}
