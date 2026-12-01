package core_password

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
	"golang.org/x/crypto/bcrypt"
)

type Config struct {
	Cost int `envconfig:"COST" default:"12"`
}

func NewConfig() (Config, error) {

	var config Config

	if err := envconfig.Process("PASSWORD", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	if config.Cost < bcrypt.MinCost || config.Cost > bcrypt.MaxCost {
		return Config{}, fmt.Errorf(
			"invalid bcrypt cost %d (allowed %d-%d)",
			config.Cost, bcrypt.MinCost, bcrypt.MaxCost,
		)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get Password config: %w", err)
		panic(err)
	}
	return config
}
