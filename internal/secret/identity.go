package secret

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"
)

const configDirName = "cadock"
const identityFileName = "identity.txt"

type IdentityInfo struct {
	Path      string
	Identity  *age.X25519Identity
	Recipient string
	Created   bool
}

func DefaultIdentityPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, configDirName, identityFileName), nil
}

func EnsureIdentity() (IdentityInfo, error) {
	path, err := DefaultIdentityPath()
	if err != nil {
		return IdentityInfo{}, err
	}
	return EnsureIdentityAt(path)
}

func EnsureIdentityAt(path string) (IdentityInfo, error) {
	if path == "" {
		return IdentityInfo{}, errors.New("identity path is required")
	}

	content, err := os.ReadFile(path)
	if err == nil {
		identity, parseErr := age.ParseX25519Identity(strings.TrimSpace(string(content)))
		if parseErr != nil {
			return IdentityInfo{}, fmt.Errorf("parse age identity %s: %w", path, parseErr)
		}
		return IdentityInfo{
			Path:      path,
			Identity:  identity,
			Recipient: identity.Recipient().String(),
			Created:   false,
		}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return IdentityInfo{}, err
	}

	identity, err := age.GenerateX25519Identity()
	if err != nil {
		return IdentityInfo{}, err
	}

	err = os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		return IdentityInfo{}, err
	}

	err = os.WriteFile(path, []byte(identity.String()+"\n"), 0o600)
	if err != nil {
		return IdentityInfo{}, err
	}

	return IdentityInfo{
		Path:      path,
		Identity:  identity,
		Recipient: identity.Recipient().String(),
		Created:   true,
	}, nil
}
