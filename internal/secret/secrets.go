package secret

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func Get(secretFile string, key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", errors.New("secret key is required")
	}
	values, err := ReadSecrets(secretFile)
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
	return "", fmt.Errorf("secret %q not found", key)
}

func Set(secretFile string, recipientsFile string, key string, value string) error {
	key = strings.TrimSpace(key)
	if !isEnvKey(key) {
		return fmt.Errorf("invalid secret key %q", key)
	}
	values, err := ReadSecrets(secretFile)
	if err != nil {
		return err
	}
	values[key] = value
	return writeSecretContent(secretFile, recipientsFile, formatDotenv(values))
}

func Remove(secretFile string, recipientsFile string, key string) error {
	key = strings.TrimSpace(key)
	if !isEnvKey(key) {
		return fmt.Errorf("invalid secret key %q", key)
	}

	values, err := ReadSecrets(secretFile)
	if err != nil {
		return err
	}
	delete(values, key)

	return writeSecretContent(secretFile, recipientsFile, formatDotenv(values))
}

func Edit(secretFile string, recipientsFile string, editor string) error {
	content, err := readSecretContent(secretFile)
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
	if editor == "" {
		editor = "vim"
	}
	if editor != "vim" && editor != "nano" {
		return fmt.Errorf("unsupported editor %q; use vim or nano", editor)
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
	return writeSecretContent(secretFile, recipientsFile, editedContent)
}

func Rekey(secretFile string, recipientsFile string) error {
	content, err := readSecretContent(secretFile)
	if err != nil {
		return err
	}
	return writeSecretContent(secretFile, recipientsFile, content)
}

func ReadSecrets(secretFile string) (map[string]string, error) {
	content, err := readSecretContent(secretFile)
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

func readSecretContent(secretFile string) ([]byte, error) {
	_, err := os.Stat(secretFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []byte{}, nil
		}
		return nil, err
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	identityPath := filepath.Join(configDir, configDirName, identityFileName)
	if _, err := os.Stat(identityPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("age identity file %s not found; run `cadock init`", identityPath)
		}
		return nil, err
	}
	return decryptFile(secretFile, identityPath)
}

func writeSecretContent(secretFile string, recipientsFile string, content []byte) error {
	if _, err := os.Stat(recipientsFile); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("recipients file %s not found; run `cadock init` or `cadock recipient add`", recipientsFile)
		}
		return err
	}
	recipients, err := ReadRecipients(recipientsFile)
	if err != nil {
		return err
	}
	return encryptFile(secretFile, content, recipients)
}

func formatDotenv(values map[string]string) []byte {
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
