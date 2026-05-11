package secret

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"

	"filippo.io/age"
)

// DecryptFile decrypts an age file with the provided identity path.
func DecryptFile(path string, identityPath string) ([]byte, error) {
	identityFile, err := os.Open(identityPath)
	if err != nil {
		return nil, err
	}
	defer identityFile.Close()

	identities, err := age.ParseIdentities(identityFile)
	if err != nil {
		return nil, err
	}

	secretFile, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer secretFile.Close()

	reader, err := age.Decrypt(secretFile, identities...)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	_, err = io.Copy(&out, reader)
	if err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

func EncryptFile(path string, content []byte, recipients []age.Recipient) error {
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
	defer tempFile.Close()

	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	writer, err := age.Encrypt(tempFile, recipients...)
	if err != nil {
		return err
	}
	defer writer.Close()

	_, err = io.Copy(writer, bytes.NewReader(content))
	if err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}
