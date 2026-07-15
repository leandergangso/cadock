package secret

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"filippo.io/age"
)

const configDirName = "cadock"
const identityFileName = "identity.txt"

type IdentityInfo struct {
	Path         string
	Identity     *age.X25519Identity
	RecipientKey string
	Created      bool
}

func EnsureIdentity() (IdentityInfo, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return IdentityInfo{}, err
	}
	path := filepath.Join(configDir, configDirName, identityFileName)
	return EnsureIdentityAt(path)
}

func EnsureIdentityAt(path string) (IdentityInfo, error) {
	if path == "" {
		return IdentityInfo{}, errors.New("identity path is required")
	}

	content, err := os.ReadFile(path)
	if err == nil {
		var secretKey string
		scanner := bufio.NewScanner(strings.NewReader(string(content)))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if strings.HasPrefix(line, "AGE-SECRET-KEY-") {
				secretKey = line
				break
			}
		}
		if secretKey == "" {
			return IdentityInfo{}, fmt.Errorf("no valid AGE-SECRET-KEY found in %s", path)
		}
		identity, parseErr := age.ParseX25519Identity(secretKey)
		if parseErr != nil {
			return IdentityInfo{}, fmt.Errorf("parse age identity %s: %w", path, parseErr)
		}
		return IdentityInfo{
			Path:         path,
			Identity:     identity,
			RecipientKey: identity.Recipient().String(),
			Created:      false,
		}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return IdentityInfo{}, err
	}

	identity, err := age.GenerateX25519Identity()
	if err != nil {
		return IdentityInfo{}, err
	}
	recipientKey := identity.Recipient().String()

	err = os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		return IdentityInfo{}, err
	}

	err = os.WriteFile(path, fmt.Appendf(nil, "# created: %s\n# public key: %s\n%s\n",
		time.Now().Format(time.RFC3339),
		recipientKey,
		identity.String(),
	), 0o600)
	if err != nil {
		return IdentityInfo{}, err
	}

	return IdentityInfo{
		Path:         path,
		Identity:     identity,
		RecipientKey: recipientKey,
		Created:      true,
	}, nil
}
