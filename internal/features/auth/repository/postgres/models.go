package auth_postgres_repository

import (
	"time"
)

type RefreshTokenModel struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
}
