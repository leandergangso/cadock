package run

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

func NewLocal() *local {
	return &local{}
}

type local struct {
	mu     sync.RWMutex
	output OutputFn
}

func (l *local) SetOutput(output OutputFn) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.output = output
}

func (l *local) Run(ctx context.Context, label string, script string, opts ...Option) (Result, error) {
	var result Result

	cmdCtx := newContext(opts...)

	if cmdCtx.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cmdCtx.Timeout)
		defer cancel()
	}

	script = strings.TrimSpace(script)
	if script == "" {
		return result, fmt.Errorf("script is empty")
	}
	script = "set -euo pipefail\n" + script + "\n"

	cmd := exec.CommandContext(ctx, "bash", "-s")
	cmd.Stdin = strings.NewReader(script)

	l.mu.RLock()
	output := l.output
	l.mu.RUnlock()

	stdout := newStreamWriter(output)
	stderr := newStreamWriter(output)

	cmd.Stdout = stdout
	cmd.Stderr = stderr

	waitErr := cmd.Run()

	stdout.Flush()
	stderr.Flush()

	result = Result{
		Target:   "local",
		Label:    label,
		Stdout:   stdout.Text(),
		Stderr:   stderr.Text(),
		ExitCode: exitCode(waitErr),
	}

	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return result, fmt.Errorf("interrupted")
		}
		return result, ctx.Err()
	}

	if waitErr != nil {
		return result, &ExitError{Result: result, Err: waitErr}
	}

	return result, nil
}
