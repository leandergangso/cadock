package run

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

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

func WithOutput(output OutputFn) Option {
	return func(ctx *commandCtx) {
		ctx.Output = output
		ctx.hasOutput = true
	}
}

func normalizeScript(script string) (string, error) {
	script = strings.TrimSpace(script)
	if script == "" {
		return "", fmt.Errorf("script is empty")
	}
	return "set -euo pipefail\n" + script + "\n", nil
}

func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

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
