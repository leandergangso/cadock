package secret

import (
	"errors"
	"os"

	"github.com/goccy/go-yaml"
)

const DefaultSecretsFile = ".cadock/secrets.env.age"
const DefaultRecipientsFile = ".cadock/recipients.txt"

type Paths struct {
	SecretsFile    string
	RecipientsFile string
}

// ResolvePaths returns the secret file paths configured by deploy.yaml.
//
// It intentionally parses only the secrets section instead of loading the full
// deploy file, so secret commands still work while deploy.yaml is incomplete.
func ResolvePaths(configFile string) (Paths, error) {
	paths := Paths{
		SecretsFile:    DefaultSecretsFile,
		RecipientsFile: DefaultRecipientsFile,
	}

	if configFile == "" {
		return paths, nil
	}

	content, err := os.ReadFile(configFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return paths, nil
		}

		return Paths{}, err
	}

	var config struct {
		Secrets *struct {
			File       string `json:"file"`
			Recipients string `json:"recipients"`
		} `json:"secrets"`
	}

	err = yaml.Unmarshal(content, &config)
	if err != nil {
		return Paths{}, err
	}

	if config.Secrets == nil {
		return paths, nil
	}

	if config.Secrets.File != "" {
		paths.SecretsFile = config.Secrets.File
	}

	if config.Secrets.Recipients != "" {
		paths.RecipientsFile = config.Secrets.Recipients
	}

	return paths, nil
}
