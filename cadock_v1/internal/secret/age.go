package secret

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"
)

// LoadAgeDotenv decrypts an age-encrypted dotenv file.
func LoadAgeDotenv(path string, identityPath string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}

	identityPath = ResolveIdentityPath(identityPath)

	identities, err := LoadIdentities(identityPath)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader, err := age.Decrypt(file, identities...)
	if err != nil {
		return nil, err
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	return ParseDotenv(data)
}

// LoadIdentities reads one or more age identities from a file.
func LoadIdentities(path string) ([]age.Identity, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var identities []age.Identity
	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		identity, err := age.ParseX25519Identity(line)
		if err != nil {
			return nil, err
		}

		identities = append(identities, identity)
	}

	return identities, nil
}

// ResolveIdentityPath returns the configured or default age identity path.
func ResolveIdentityPath(path string) string {
	if path != "" {
		return expandHome(path)
	}

	fromEnv := os.Getenv("CADOCK_AGE_IDENTITY")
	if fromEnv != "" {
		return expandHome(fromEnv)
	}

	return expandHome("~/.config/cadock/age.txt")
}

func expandHome(path string) string {
	if path == "" || path[0] != '~' {
		return path
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}

	if path == "~" {
		return home
	}

	return filepath.Join(home, strings.TrimPrefix(path, "~/"))
}
