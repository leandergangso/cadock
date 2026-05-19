package run

import (
	"fmt"
	"strings"
)

// Result is the captured result of a local or SSH command.
type Result struct {
	Target   string
	Label    string
	Stdout   string
	Stderr   string
	ExitCode int
}

// OK reports whether the command exited successfully.
func (r Result) OK() bool {
	return r.ExitCode == 0
}

// ExitError wraps a failed command result.
type ExitError struct {
	Result Result
	Err    error
}

// Error returns a human-readable command failure message.
func (e *ExitError) Error() string {
	stderr := strings.TrimSpace(e.Result.Stderr)
	if e.Result.ExitCode == 255 {
		msg := stderr
		if msg == "" {
			msg = e.Err.Error()
		}
		return msg
	}
	if e.Result.Target != "" {
		msg := fmt.Sprintf("command %q failed on %s with exit code %d", e.Result.Label, e.Result.Target, e.Result.ExitCode)
		if stderr != "" {
			return msg + ": " + stderr
		}
		return msg
	}
	msg := fmt.Sprintf("command %q failed with exit code %d", e.Result.Label, e.Result.ExitCode)
	if stderr != "" {
		return msg + ": " + stderr
	}
	return msg
}

// Unwrap returns the underlying exec error.
func (e *ExitError) Unwrap() error {
	return e.Err
}
