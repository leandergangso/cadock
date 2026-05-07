package secrets

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"filippo.io/age"
)

func DecryptFile(path, identityPath string) ([]byte, error) {
	idBytes, err := os.ReadFile(identityPath)
	if err != nil {
		return nil, fmt.Errorf("read age identity: %w", err)
	}
	ids, err := age.ParseIdentities(bytes.NewReader(idBytes))
	if err != nil {
		return nil, err
	}
	in, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	r, err := age.Decrypt(in, ids...)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}

func EncryptFile(path string, plaintext []byte, recipients []string) error {
	if len(recipients) == 0 {
		return fmt.Errorf("at least one age recipient is required")
	}
	recs := make([]age.Recipient, 0, len(recipients))
	for _, raw := range recipients {
		r, err := age.ParseX25519Recipient(raw)
		if err != nil {
			return fmt.Errorf("invalid recipient %q: %w", raw, err)
		}
		recs = append(recs, r)
	}
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, recs...)
	if err != nil {
		return err
	}
	if _, err := w.Write(plaintext); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o600)
}

func DecryptDotenv(path, identityPath string) (map[string]string, error) {
	b, err := DecryptFile(path, identityPath)
	if err != nil {
		return nil, err
	}
	return ParseDotenv(b)
}
