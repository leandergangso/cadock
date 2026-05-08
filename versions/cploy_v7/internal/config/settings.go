package config

import (
	"os"
	"path/filepath"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	DeployConfigPath string `env:"CPLOY_CONFIG" envDefault:"deploy.yaml"`
	AgeIdentityPath  string `env:"CPLOY_AGE_IDENTITY"`
	DryRun           bool   `env:"CPLOY_DRY_RUN" envDefault:"false"`
}

func Load() (Config, error) {
	var s Config
	if err := env.Parse(&s); err != nil {
		return s, err
	}
	if s.AgeIdentityPath == "" {
		if home, err := os.UserHomeDir(); err == nil {
			s.AgeIdentityPath = filepath.Join(home, ".config", "cadock", "age.key")
		}
	}
	return s, nil
}
