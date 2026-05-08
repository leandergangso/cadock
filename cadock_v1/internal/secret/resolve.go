package secret

import (
	"fmt"
	"maps"
	"os"
	"strings"
)

// ResolveSecretRef resolves a sensitive reference from encrypted secrets or the local environment.
func ResolveSecretRef(ref string, secrets map[string]string) (string, error) {
	if ref == "" {
		return "", nil
	}

	key := ref
	mode := "auto"

	if after, ok := strings.CutPrefix(ref, "secret:"); ok {
		key = after
		mode = "secret"
	}

	if after, ok := strings.CutPrefix(ref, "env:"); ok {
		key = after
		mode = "env"
	}

	if mode == "secret" || mode == "auto" {
		value, ok := secrets[key]
		if ok {
			return value, nil
		}
	}

	if mode == "env" || mode == "auto" {
		value, ok := os.LookupEnv(key)
		if ok {
			return value, nil
		}
	}

	return "", fmt.Errorf("secret reference %q was not found in secrets file or environment", ref)
}

// BuildRuntimeEnv merges plain env, inline env, and selected secrets.
func BuildRuntimeEnv(envFile string, inline map[string]string, secretKeys []string, secretValues map[string]string) (map[string]string, error) {
	result, err := LoadDotenv(envFile, true)
	if err != nil {
		return nil, err
	}

	maps.Copy(result, inline)

	for _, key := range secretKeys {
		value, ok := secretValues[key]
		if !ok {
			return nil, fmt.Errorf("secret key %q is missing", key)
		}

		result[key] = value
	}

	return result, nil
}

// Redactor replaces known secret values in user-facing output.
type Redactor struct {
	values []string
}

// NewRedactor creates a redactor from a secret map.
func NewRedactor(secrets map[string]string) Redactor {
	var values []string

	for _, value := range secrets {
		if value != "" {
			values = append(values, value)
		}
	}

	return Redactor{values: values}
}

// Redact removes known secret values from text.
func (r Redactor) Redact(text string) string {
	for _, value := range r.values {
		text = strings.ReplaceAll(text, value, "[redacted]")
	}

	return text
}
