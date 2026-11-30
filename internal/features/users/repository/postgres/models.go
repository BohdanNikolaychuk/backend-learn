package users_postgres_repository

import (
	"time"
)

type UserModel struct {
	ID        string
	Version   int
	Email     string
	Password  string
	FullName  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
