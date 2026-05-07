package app

import (
	"github.com/caarlos0/env/v11"
)

type Settings struct {
	AgeIdentityPath string `env:"CADDYDEPLOY_AGE_IDENTITY" envDefault:"~/.config/caddydeploy/age.txt"`
	DockerHost      string `env:"DOCKER_HOST" envDefault:"unix:///var/run/docker.sock"`
}

func LoadSettings() (Settings, error) {
	var s Settings
	if err := env.Parse(&s); err != nil {
		return Settings{}, err
	}
	return s, nil
}
