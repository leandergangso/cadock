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

// IdentityInfo describes the local age identity used by Cadock.
//
// The identity is stored outside the project directory because it is a private
// key and should never be committed to git.
type IdentityInfo struct {
	Path      string
	Identity  *age.X25519Identity
	Recipient string
	Created   bool
}

// DefaultIdentityPath returns the default local age identity path.
func DefaultIdentityPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, configDirName, identityFileName), nil
}

// EnsureIdentity loads the default local age identity or creates one.
func EnsureIdentity() (IdentityInfo, error) {
	path, err := DefaultIdentityPath()
	if err != nil {
		return IdentityInfo{}, err
	}
	return EnsureIdentityAt(path)
}

// EnsureIdentityAt loads an age identity from path or creates one.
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

	dir := filepath.Dir(path)

	err = os.MkdirAll(dir, 0o700)
	if err != nil {
		return IdentityInfo{}, err
	}

	content = []byte(identity.String() + "\n")

	err = os.WriteFile(path, content, 0o600)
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
