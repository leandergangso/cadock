package run

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

// Runner executes shell scripts either locally or over SSH.
type Runner interface {
	Run(ctx context.Context, label string, script string, opts ...Option) (Result, error)
}

type OutputFn func(line string)
type Option func(*commandCtx)

type commandCtx struct {
	Timeout   time.Duration
	Output    OutputFn
	hasOutput bool
}

func newContext(opts ...Option) commandCtx {
	var ctx commandCtx
	for _, opt := range opts {
		opt(&ctx)
	}
	return ctx
}

func WithTimeout(timeout time.Duration) Option {
	return func(ctx *commandCtx) {
		ctx.Timeout = timeout
	}
}

// WithOutput overrides the runner output stream for a single command.
func WithOutput(output OutputFn) Option {
	return func(ctx *commandCtx) {
		ctx.Output = output
		ctx.hasOutput = true
	}
}

// normalizeScript trims and wraps shell scripts with strict shell options.
func normalizeScript(script string) (string, error) {
	script = strings.TrimSpace(script)
	if script == "" {
		return "", fmt.Errorf("script is empty")
	}
	return "set -euo pipefail\n" + script + "\n", nil
}

// ShellQuote returns a single-quoted shell string.
func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// PipePayload returns a shell snippet that decodes payload bytes and pipes them to a command.
func PipePayload(payload []byte, command string) string {
	encoded := base64.StdEncoding.EncodeToString(payload)
	return fmt.Sprintf(`body="$(
base64 -d <<'CADOCK_PAYLOAD'
%s
CADOCK_PAYLOAD
)"
%s
`, encoded, command)
}
