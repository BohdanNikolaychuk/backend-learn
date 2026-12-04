package core_password

import (
	"fmt"

	core_errors "github.com/BohdanNikolaychuk/backend-learn/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

type Hasher struct {
	cost      int
	dummyHash string
}

func NewHasher(config Config) Hasher {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("dummy"), config.Cost)
	return Hasher{cost: config.Cost, dummyHash: string(dummy)}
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

func (h Hasher) DummyCompare(plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(h.dummyHash), []byte(plain))
}
