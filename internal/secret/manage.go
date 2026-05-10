package secret

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"filippo.io/age"
	"github.com/joho/godotenv"
)

// Get returns a secret value by key.
//
// It first looks in the encrypted Cadock secrets file, then falls back to the
// local environment. The env fallback is useful for CI or one-off local usage.
func Get(configFile string, key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", errors.New("secret key is required")
	}
	values, err := loadSecrets(configFile)
	if err != nil {
		return "", err
	}
	value, ok := values[key]
	if ok {
		return value, nil
	}
	value, ok = os.LookupEnv(key)
	if ok {
		return value, nil
	}
	return "", fmt.Errorf("secret %q not found", key)
}

// ListKeys returns sorted secret keys from the encrypted secrets file.
func ListKeys(configFile string) ([]string, error) {
	values, err := loadSecrets(configFile)
	if err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys, nil
}

// Set adds or updates one encrypted secret.
func Set(configFile string, key string, value string) error {
	if !isEnvKey(key) {
		return fmt.Errorf("invalid secret key %q", key)
	}

	values, err := loadSecrets(configFile)
	if err != nil {
		return err
	}

	values[key] = value

	return saveSecrets(configFile, values)
}

// Edit opens the decrypted secrets in $EDITOR and re-encrypts after editing.
func Edit(configFile string) error {
	content, err := loadSecretContent(configFile)
	if err != nil {
		return err
	}

	tempFile, err := os.CreateTemp("", "cadock-secrets-*.env")
	if err != nil {
		return err
	}

	tempPath := tempFile.Name()

	defer os.Remove(tempPath)

	err = tempFile.Chmod(0o600)
	if err != nil {
		tempFile.Close()
		return err
	}

	_, err = tempFile.Write(content)
	if err != nil {
		tempFile.Close()
		return err
	}

	err = tempFile.Close()
	if err != nil {
		return err
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	command := exec.Command(editor, tempPath)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	err = command.Run()
	if err != nil {
		return err
	}

	editedContent, err := os.ReadFile(tempPath)
	if err != nil {
		return err
	}

	_, err = godotenv.Parse(bytes.NewReader(editedContent))
	if err != nil {
		return fmt.Errorf("parse edited secrets: %w", err)
	}

	return saveSecretContent(configFile, editedContent)
}

// Rekey re-encrypts the secrets file with the current recipients file.
func Rekey(configFile string) error {
	content, err := loadSecretContent(configFile)
	if err != nil {
		return err
	}

	return saveSecretContent(configFile, content)
}

func loadSecrets(configFile string) (map[string]string, error) {
	content, err := loadSecretContent(configFile)
	if err != nil {
		return nil, err
	}

	if len(strings.TrimSpace(string(content))) == 0 {
		return map[string]string{}, nil
	}

	values, err := godotenv.Parse(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}

	return values, nil
}

func saveSecrets(configFile string, values map[string]string) error {
	content := renderDotenv(values)

	return saveSecretContent(configFile, content)
}

func loadSecretContent(configFile string) ([]byte, error) {
	paths, err := ResolvePaths(configFile)
	if err != nil {
		return nil, err
	}

	_, err = os.Stat(paths.SecretsFile)
	if errors.Is(err, os.ErrNotExist) {
		return []byte{}, nil
	}

	if err != nil {
		return nil, err
	}

	identity, err := EnsureIdentity()
	if err != nil {
		return nil, err
	}

	return DecryptFile(paths.SecretsFile, identity.Path)
}

func saveSecretContent(configFile string, content []byte) error {
	paths, err := ResolvePaths(configFile)
	if err != nil {
		return err
	}

	_, err = EnsureRecipientsFile(paths.RecipientsFile, false)
	if err != nil {
		return err
	}

	recipients, err := readRecipients(paths.RecipientsFile)
	if err != nil {
		return err
	}

	return encryptFile(paths.SecretsFile, content, recipients)
}

func encryptFile(path string, content []byte, recipients []age.Recipient) error {
	if path == "" {
		return errors.New("secrets file path is required")
	}

	if len(recipients) == 0 {
		return errors.New("at least one age recipient is required")
	}

	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(filepath.Dir(path), ".secrets-*.age")
	if err != nil {
		return err
	}

	tempPath := tempFile.Name()

	defer os.Remove(tempPath)

	writer, err := age.Encrypt(tempFile, recipients...)
	if err != nil {
		tempFile.Close()
		return err
	}

	_, err = io.Copy(writer, bytes.NewReader(content))
	if err != nil {
		writer.Close()
		tempFile.Close()
		return err
	}

	err = writer.Close()
	if err != nil {
		tempFile.Close()
		return err
	}

	err = tempFile.Close()
	if err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}

func renderDotenv(values map[string]string) []byte {
	var builder strings.Builder

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		builder.WriteString(key)
		builder.WriteString("=")
		builder.WriteString(quoteDotenvValue(values[key]))
		builder.WriteString("\n")
	}

	return []byte(builder.String())
}

func quoteDotenvValue(value string) string {
	if value == "" {
		return `""`
	}

	needsQuote := strings.ContainsAny(value, " \t\r\n#\"'=$`\\")
	if !needsQuote {
		return value
	}

	return strconv.Quote(value)
}

func isEnvKey(key string) bool {
	if key == "" {
		return false
	}

	for index, char := range key {
		valid := char == '_' ||
			char >= 'A' && char <= 'Z' ||
			char >= 'a' && char <= 'z' ||
			index > 0 && char >= '0' && char <= '9'

		if !valid {
			return false
		}
	}

	return true
}
