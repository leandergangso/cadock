package run

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

type streamWriter struct {
	mu     sync.Mutex
	text   strings.Builder
	line   strings.Builder
	output OutputFn
}

func newStreamWriter(output OutputFn) *streamWriter {
	return &streamWriter{
		output: output,
	}
}

func (w *streamWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.text.Write(p)

	for _, b := range p {
		if b == '\r' || b == '\n' {
			w.emitLineLocked()
			continue
		}

		w.line.WriteByte(b)
	}

	return len(p), nil
}

func (w *streamWriter) Text() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.text.String()
}

func (w *streamWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.line.Len() > 0 {
		w.emitLineLocked()
	}
}

func (w *streamWriter) emitLineLocked() {
	if w.output != nil {
		w.output(w.line.String())
	}
	w.line.Reset()
}

func normalizeScript(script string) (string, error) {
	script = strings.TrimSpace(script)
	if script == "" {
		return "", fmt.Errorf("script is empty")
	}
	return "set -euo pipefail\n" + script + "\n", nil
}

func runScript(ctx context.Context, program string, args []string, script string, output OutputFn, label string, target string) (Result, error) {
	var result Result

	script, err := normalizeScript(script)
	if err != nil {
		return result, err
	}

	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}

	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Stdin = strings.NewReader(script)

	stdout := newStreamWriter(output)
	stderr := newStreamWriter(output)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err = cmd.Run()
	stdout.Flush()
	stderr.Flush()

	result = Result{
		Target:   target,
		Label:    label,
		Stdout:   stdout.Text(),
		Stderr:   stderr.Text(),
		ExitCode: exitCode(err),
	}
	if err == nil {
		return result, nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return result, fmt.Errorf("interrupted")
	}
	return result, &ExitError{Result: result, Err: err}
}
