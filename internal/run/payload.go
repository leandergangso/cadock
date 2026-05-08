package run

import (
	"encoding/base64"
	"fmt"
)

// PipePayload returns a shell snippet that pipes payload bytes to command stdin.
//
// This is useful because run.Local and run.SSH use stdin to pass the script to
// bash -s. Commands that need stdin, such as docker login --password-stdin or
// curl --data-binary @-, should receive payload through the generated script
// instead.
//
// The payload is base64 encoded for shell-safe transport. This is not encryption.
func PipePayload(payload []byte, command string) string {
	encoded := base64.StdEncoding.EncodeToString(payload)
	return fmt.Sprintf(`base64 -d <<'CADOCK_PAYLOAD' | %s
%s
CADOCK_PAYLOAD
`, command, encoded)
}
