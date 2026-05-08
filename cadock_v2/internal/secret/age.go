package secret

import (
	"bytes"
	"io"
	"os"

	"filippo.io/age"
	"filippo.io/age/armor"
)

// DecryptFile decrypts an age encrypted file using an identity file.
func DecryptFile(path string, identityPath string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}

	identityContent, err := os.ReadFile(identityPath)
	if err != nil {
		return nil, err
	}

	identities, err := age.ParseIdentities(bytes.NewReader(identityContent))
	if err != nil {
		return nil, err
	}

	ciphertext, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer ciphertext.Close()

	reader, err := age.Decrypt(ciphertext, identities...)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(reader)
}

// EncryptArmored encrypts plaintext to age armor using recipients.
func EncryptArmored(plaintext []byte, recipients []age.Recipient) ([]byte, error) {
	var buffer bytes.Buffer
	armorWriter := armor.NewWriter(&buffer)

	writer, err := age.Encrypt(armorWriter, recipients...)
	if err != nil {
		return nil, err
	}

	_, err = writer.Write(plaintext)
	if err != nil {
		return nil, err
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	err = armorWriter.Close()
	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
