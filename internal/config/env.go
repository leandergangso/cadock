package config

import (
	"maps"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/leandergangso/cadock/internal/secret"
)

func runtimeEnv(configPath string, envFileRef string, inline map[string]string, secrets []string) (map[string]string, error) {
	env := map[string]string{}

	if envFileRef != "" {
		envFile := envFileRef
		if !filepath.IsAbs(envFile) {
			envFile = filepath.Join(filepath.Dir(configPath), envFile)
		}
		if _, err := os.Stat(envFile); err != nil {
			return nil, err
		}
		values, err := godotenv.Read(envFile)
		if err != nil {
			return nil, err
		}
		maps.Copy(env, values)
	}

	maps.Copy(env, inline)

	for _, key := range secrets {
		value, err := secret.Get(configPath, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}

	return env, nil
}
