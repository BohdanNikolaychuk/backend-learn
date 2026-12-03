package core_jwt

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Secret    string        `envconfig:"SECRET" required:"true"`
	AccessTTL time.Duration `envconfig:"ACCESS_TTL" default:"15m"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("JWT", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	if len(config.Secret) < 32 {
		return Config{}, fmt.Errorf("JWT secret too short (need ≥32 bytes)")
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get JWT config: %w", err)
		panic(err)
	}
	return config
}
