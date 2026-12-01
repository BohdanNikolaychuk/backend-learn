package core_password

import (
	"fmt"

	core_errors "github.com/BohdanNikolaychuk/backend-learn/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

type Hasher struct {
	cost int
}

func NewHasher(config Config) Hasher {
	return Hasher{cost: config.Cost}
}

func (h Hasher) Hash(plain string) (string, error) {
	if len(plain) > 72 {
		return "", fmt.Errorf("password too long: %w", core_errors.ErrInvalidArgument)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(plain), h.cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hash), nil
}

func (h Hasher) Compare(hash, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
}
