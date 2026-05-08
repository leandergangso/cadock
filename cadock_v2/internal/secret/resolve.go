package secret

import (
	"fmt"
	"os"
	"strings"
)

// Store contains decrypted secrets.
type Store struct {
	Values map[string]string
}

// NewStore creates a secret store from key/value pairs.
func NewStore(values map[string]string) Store {
	if values == nil {
		values = map[string]string{}
	}

	return Store{Values: values}
}

// ResolveSensitive resolves a sensitive reference from encrypted secrets or local env.
// It never falls back to the raw input value.
func (store Store) ResolveSensitive(ref string) (string, error) {
	key := strings.TrimPrefix(ref, "secret:")
	key = strings.TrimPrefix(key, "env:")

	value, ok := store.Values[key]
	if ok {
		return value, nil
	}

	value = os.Getenv(key)
	if value != "" {
		return value, nil
	}

	return "", fmt.Errorf("missing sensitive value %q", key)
}

// Pick returns only selected secret keys.
func (store Store) Pick(keys []string) (map[string]string, error) {
	values := map[string]string{}

	for _, key := range keys {
		value, ok := store.Values[key]
		if !ok {
			return nil, fmt.Errorf("missing secret key %q", key)
		}

		values[key] = value
	}

	return values, nil
}
