package core_token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
)

type Issuer struct {
	ttl time.Duration
}

func NewIssuer(config Config) Issuer {
	return Issuer{ttl: config.RefreshTTL}
}

// IssueRefresh returns the RAW token (handed to the client, never stored) and a
// domain.RefreshToken carrying its sha256 hash and expiry (persisted in the DB).
func (i Issuer) IssueRefresh() (string, domain.RefreshToken, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", domain.RefreshToken{}, fmt.Errorf("generate refresh token: %w", err)
	}

	raw := base64.RawURLEncoding.EncodeToString(b)

	token := domain.RefreshToken{
		TokenHash: i.Hash(raw),
		ExpiresAt: time.Now().Add(i.ttl),
	}

	return raw, token, nil
}

// Hash returns the sha256 hex digest used to store and later look up a refresh
// token: the client sends the raw value, the server hashes it and matches.
func (i Issuer) Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
