package secret

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"filippo.io/age"
)

// RecipientsFileResult describes the created or existing recipients file.
type RecipientsFileResult struct {
	Path     string
	Created  bool
	Identity IdentityInfo
}

type RecipientEntry struct {
	Recipient string
	Comment   string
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

	content := recipientsFileContent([]RecipientEntry{{
		Recipient: identity.Recipient,
		Comment:   defaultRecipientComment(),
	}})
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

func ListRecipients(configFile string) ([]RecipientEntry, error) {
	paths, err := ResolvePaths(configFile)
	if err != nil {
		return nil, err
	}
	return ReadRecipientEntries(paths.RecipientsFile)
}

func AddRecipient(configFile string, recipient string, comment string) error {
	paths, err := ResolvePaths(configFile)
	if err != nil {
		return err
	}
	entries, err := ReadRecipientEntries(paths.RecipientsFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	recipient = strings.TrimSpace(recipient)
	if err := validateRecipient(recipient); err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Recipient == recipient {
			return fmt.Errorf("recipient already exists")
		}
	}
	entries = append(entries, RecipientEntry{
		Recipient: recipient,
		Comment:   strings.TrimSpace(comment),
	})
	return WriteRecipientEntries(paths.RecipientsFile, entries)
}

func RemoveRecipient(configFile string, recipient string) error {
	paths, err := ResolvePaths(configFile)
	if err != nil {
		return err
	}
	entries, err := ReadRecipientEntries(paths.RecipientsFile)
	if err != nil {
		return err
	}
	recipient = strings.TrimSpace(recipient)
	kept := entries[:0]
	removed := false
	for _, entry := range entries {
		if entry.Recipient == recipient {
			removed = true
			continue
		}
		kept = append(kept, entry)
	}
	if !removed {
		return fmt.Errorf("recipient not found")
	}
	if len(kept) == 0 {
		return fmt.Errorf("cannot remove the last recipient")
	}
	return WriteRecipientEntries(paths.RecipientsFile, kept)
}

func SetRecipientComment(configFile string, recipient string, comment string) error {
	paths, err := ResolvePaths(configFile)
	if err != nil {
		return err
	}
	entries, err := ReadRecipientEntries(paths.RecipientsFile)
	if err != nil {
		return err
	}
	recipient = strings.TrimSpace(recipient)
	found := false
	for i := range entries {
		if entries[i].Recipient == recipient {
			entries[i].Comment = strings.TrimSpace(comment)
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("recipient not found")
	}
	return WriteRecipientEntries(paths.RecipientsFile, entries)
}

func ReadRecipientEntries(path string) ([]RecipientEntry, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var entries []RecipientEntry
	var pending []string
	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			pending = nil
			continue
		}
		if strings.HasPrefix(line, "#") {
			text := strings.TrimSpace(strings.TrimPrefix(line, "#"))
			if text != "" {
				pending = append(pending, text)
			}
			continue
		}
		if err := validateRecipient(line); err != nil {
			return nil, fmt.Errorf("error at line %d: %w", lineNumber, err)
		}
		entries = append(entries, RecipientEntry{
			Recipient: line,
			Comment:   strings.Join(pending, " "),
		})
		pending = nil
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no recipients found")
	}
	return entries, nil
}

func WriteRecipientEntries(path string, entries []RecipientEntry) error {
	if len(entries) == 0 {
		return fmt.Errorf("at least one recipient is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, recipientsFileContent(entries), 0o644)
}

func recipientsFileContent(entries []RecipientEntry) []byte {
	var builder strings.Builder
	builder.WriteString(`# Age recipients used to encrypt Cadock secrets.
#
# This file is public and should be committed to git.
# Do not put AGE-SECRET-KEY values in this file.

`)
	for _, entry := range entries {
		comment := normalizeRecipientComment(entry.Comment)
		if comment != "" {
			builder.WriteString("# ")
			builder.WriteString(comment)
			builder.WriteString("\n")
		}
		builder.WriteString(entry.Recipient)
		builder.WriteString("\n\n")
	}
	return []byte(builder.String())
}

func validateRecipient(recipient string) error {
	_, err := age.ParseRecipients(strings.NewReader(recipient + "\n"))
	return err
}

func normalizeRecipientComment(comment string) string {
	comment = strings.ReplaceAll(comment, "\r", " ")
	comment = strings.ReplaceAll(comment, "\n", " ")
	comment = strings.TrimSpace(comment)
	comment = strings.TrimPrefix(comment, "#")
	return strings.TrimSpace(comment)
}

func defaultRecipientComment() string {
	current, err := user.Current()
	if err != nil || current.Username == "" {
		return ""
	}
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		return current.Username
	}
	return current.Username + "@" + hostname
}
