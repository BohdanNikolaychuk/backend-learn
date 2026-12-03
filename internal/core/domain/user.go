package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	core_errors "github.com/BohdanNikolaychuk/backend-learn/internal/core/errors"
)

type User struct {
	ID        string     `json:"id"`
	Version   int        `json:"version"`
	Email     string     `json:"email"`
	Password  string     `json:"-"`
	FullName  string     `json:"full_name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func NewUser(
	id string,
	version int,
	email string,
	password string,
	fullName string,
	createdAt time.Time,
	updatedAt time.Time,
	deletedAt *time.Time) User {
	return User{
		ID:        id,
		Version:   version,
		Email:     email,
		Password:  password,
		FullName:  fullName,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		DeletedAt: deletedAt,
	}
}

func NewUserUninitialized(email string, password string, fullName string) (User, error) {

	user := NewUser(
		UninitializedID,
		UninitializedVersion,
		email,
		password,
		fullName,
		time.Time{},
		time.Time{},
		nil,
	)

	user.Normalize()

	if err := user.Validate(); err != nil {
		return User{}, err
	}

	return user, nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (u *User) Normalize() {
	u.Email = NormalizeEmail(u.Email)
	u.FullName = strings.TrimSpace(u.FullName)
}

func (u *User) Validate() error {
	emailLen := len([]rune(u.Email))

	if emailLen == 0 || emailLen > 255 {
		return fmt.Errorf(
			"invalid Email len %d : %w",
			emailLen,
			core_errors.ErrInvalidArgument)
	}

	if _, err := mail.ParseAddress(u.Email); err != nil {
		return fmt.Errorf(
			"invalid Email format : %w",
			core_errors.ErrInvalidArgument)
	}

	passwordLen := len([]rune(u.Password))

	if passwordLen < 8 || passwordLen > 72 {
		return fmt.Errorf(
			"invalid Password len %d : %w",
			passwordLen,
			core_errors.ErrInvalidArgument)
	}

	fullNameLen := len([]rune(u.FullName))

	if fullNameLen < 3 || fullNameLen > 100 {
		return fmt.Errorf(
			"invalid FullName len %d : %w",
			fullNameLen,
			core_errors.ErrInvalidArgument)
	}

	return nil
}
