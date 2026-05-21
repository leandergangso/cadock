package secret

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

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
		if strings.TrimSpace(value) == "" {
			return "", fmt.Errorf("secret %q is empty", key)
		}
		return value, nil
	}
	value, ok = os.LookupEnv(key)
	if ok {
		if strings.TrimSpace(value) == "" {
			return "", fmt.Errorf("secret %q is empty", key)
		}
		return value, nil
	}
	return "", fmt.Errorf("secret %q not found", key)
}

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

func Remove(configFile string, key string) error {
	if !isEnvKey(key) {
		return fmt.Errorf("invalid secret key %q", key)
	}

	values, err := loadSecrets(configFile)
	if err != nil {
		return err
	}
	delete(values, key)

	return saveSecrets(configFile, values)
}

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

	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}

	command := exec.Command("sh", "-c", editor+` "$1"`, "sh", tempPath)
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
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []byte{}, nil
		}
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

	return EncryptFile(paths.SecretsFile, content, recipients)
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
