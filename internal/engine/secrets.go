package engine

import (
	"fmt"
	"os"
	"strings"
)

// resolveSecretRef resolves a sensitive deploy.yaml value.
//
// Sensitive scalar fields such as registry.password are treated as references,
// not literals. Resolution order is intentionally fail-closed:
//
//  1. age-decrypted target secrets dotenv
//  2. local process environment
//  3. error
//
// This prevents accidental attempts to use strings such as "GHCR_TOKEN" as the
// actual registry password when the secret is missing.
func resolveSecretRef(ref string, secretEnv map[string]string) (string, error) {
	key := strings.TrimSpace(ref)
	if key == "" {
		return "", fmt.Errorf("empty secret reference")
	}

	// Allow explicit secret:KEY / env:KEY prefixes without requiring them in the
	// common case. These are useful if a user wants to prevent one source from
	// shadowing another.
	if name, ok := strings.CutPrefix(key, "secret:"); ok {
		name = strings.TrimSpace(name)
		if name == "" {
			return "", fmt.Errorf("empty secret reference after secret:")
		}
		if value, ok := secretEnv[name]; ok && value != "" {
			return value, nil
		}
		return "", fmt.Errorf("secret %q not found in encrypted secrets file", name)
	}

	if name, ok := strings.CutPrefix(key, "env:"); ok {
		name = strings.TrimSpace(name)
		if name == "" {
			return "", fmt.Errorf("empty environment reference after env:")
		}
		if value, ok := os.LookupEnv(name); ok && value != "" {
			return value, nil
		}
		return "", fmt.Errorf("environment variable %q is not set", name)
	}

	if value, ok := secretEnv[key]; ok && value != "" {
		return value, nil
	}
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value, nil
	}

	return "", fmt.Errorf("reference %q was not found in encrypted secrets or environment", key)
}
