// Package config contains cadock's own CLI/runtime configuration.
package config

import "github.com/caarlos0/env/v11"

type Settings struct {
	AgeIdentityPath string `env:"CPLOY_AGE_IDENTITY" envDefault:"~/.config/cadock/age.txt"`
	ConfigPath      string `env:"CPLOY_CONFIG" envDefault:"deploy.yaml"`
}

func Load() (Settings, error) {
	var s Settings
	if err := env.Parse(&s); err != nil {
		return Settings{}, err
	}
	return s, nil
}
