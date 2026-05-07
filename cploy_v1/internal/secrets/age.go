package secrets

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"
)

func DecryptFile(path string, identityPath string) ([]byte, error) {
	if identityPath == "" {
		identityPath = os.Getenv("CADDYDEPLOY_AGE_IDENTITY")
	}
	if identityPath == "" {
		identityPath = "~/.config/caddydeploy/age.txt"
	}
	identityPath = expandHome(identityPath)

	identityData, err := os.ReadFile(identityPath)
	if err != nil {
		return nil, fmt.Errorf("read age identity: %w", err)
	}
	ids, err := age.ParseIdentities(bytes.NewReader(identityData))
	if err != nil {
		return nil, fmt.Errorf("parse age identity: %w", err)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open encrypted file: %w", err)
	}
	defer f.Close()

	r, err := age.Decrypt(f, ids...)
	if err != nil {
		return nil, fmt.Errorf("decrypt age file: %w", err)
	}
	plaintext, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read plaintext: %w", err)
	}
	return plaintext, nil
}

func EncryptFile(path string, plaintext []byte, recipientStrings []string) error {
	recipients := make([]age.Recipient, 0, len(recipientStrings))
	for _, raw := range recipientStrings {
		recipient, err := age.ParseX25519Recipient(strings.TrimSpace(raw))
		if err != nil {
			return fmt.Errorf("parse recipient %q: %w", raw, err)
		}
		recipients = append(recipients, recipient)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create encrypted file: %w", err)
	}
	defer f.Close()

	w, err := age.Encrypt(f, recipients...)
	if err != nil {
		return fmt.Errorf("create age writer: %w", err)
	}
	if _, err := w.Write(plaintext); err != nil {
		return fmt.Errorf("write encrypted file: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("finalize encrypted file: %w", err)
	}
	return nil
}

func expandHome(path string) string {
	if path == "~" {
		if home, err := os.UserHomeDir(); err == nil { return home }
	}
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil { return filepath.Join(home, path[2:]) }
	}
	return path
}
