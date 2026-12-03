package core_jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Issuer struct {
	secret    []byte
	accessTTL time.Duration
}

func NewIssuer(config Config) Issuer {
	return Issuer{
		secret:    []byte(config.Secret),
		accessTTL: config.AccessTTL,
	}
}

// IssueAccess signs a short-lived HS256 access token whose subject is the user id.
func (i Issuer) IssueAccess(userID string) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(i.accessTTL)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(i.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signed, nil
}
