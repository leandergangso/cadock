package secret

import (
	"bytes"
	"io"
	"os"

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
