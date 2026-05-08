package secret

import (
	"fmt"
	"os"
	"strings"
)

// ResolveRef resolves a secret reference from decrypted secrets or local env.
//
// Supported forms:
//   - KEY
//   - secret:KEY
//   - env:KEY
func ResolveRef(ref string, secrets map[string]string) (string, error) {
	if after, ok := strings.CutPrefix(ref, "secret:"); ok {
		key := after
		value, ok := secrets[key]
		if !ok {
			return "", fmt.Errorf("secret %q not found", key)
		}

		return value, nil
	}

	if after, ok := strings.CutPrefix(ref, "env:"); ok {
		key := after
		value := os.Getenv(key)
		if value == "" {
			return "", fmt.Errorf("environment variable %q not found", key)
		}

		return value, nil
	}

	value, ok := secrets[ref]
	if ok {
		return value, nil
	}

	value = os.Getenv(ref)
	if value != "" {
		return value, nil
	}

	return "", fmt.Errorf("secret reference %q not found in secrets or environment", ref)
}

// Pick returns a map with only the requested secret keys.
func Pick(source map[string]string, keys []string) (map[string]string, error) {
	out := map[string]string{}

	for _, key := range keys {
		value, ok := source[key]
		if !ok {
			return nil, fmt.Errorf("secret %q not found", key)
		}

		out[key] = value
	}

	return out, nil
}
