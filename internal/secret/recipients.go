package secret

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"filippo.io/age"
)

// RecipientsFileResult describes the created or existing recipients file.
type RecipientsFileResult struct {
	Path     string
	Created  bool
	Identity IdentityInfo
}

// EnsureRecipientsFile creates a recipients file if it does not exist.
//
// If force is true, the file is overwritten with the local Cadock recipient.
// The recipients file is public and should be committed to git.
func EnsureRecipientsFile(path string, force bool) (RecipientsFileResult, error) {
	if path == "" {
		return RecipientsFileResult{}, errors.New("recipients path is required")
	}

	identity, err := EnsureIdentity()
	if err != nil {
		return RecipientsFileResult{}, err
	}

	result := RecipientsFileResult{
		Path:     path,
		Created:  false,
		Identity: identity,
	}

	_, err = os.Stat(path)
	if err == nil && !force {
		return result, nil
	}

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return RecipientsFileResult{}, err
	}

	dir := filepath.Dir(path)

	err = os.MkdirAll(dir, 0o755)
	if err != nil {
		return RecipientsFileResult{}, err
	}

	content := recipientsFileContent(identity)
	err = os.WriteFile(path, content, 0o644)
	if err != nil {
		return RecipientsFileResult{}, err
	}

	result.Created = true

	return result, nil
}

func readRecipients(path string) ([]age.Recipient, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	recipients, err := age.ParseRecipients(file)
	if err != nil {
		return nil, err
	}

	return recipients, nil
}

func recipientsFileContent(identity IdentityInfo) []byte {
	content := fmt.Sprintf(`# Age recipients used to encrypt Cadock secrets.
#
# This file is public and should be committed to git.
# Do not put AGE-SECRET-KEY values in this file.
#
# Add one recipient per line.

%s
`, identity.Recipient)

	return []byte(content)
}
