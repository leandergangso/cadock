package run

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func NewLocal(defaultOutput OutputFn) local {
	return local{
		defaultOutput: defaultOutput,
	}
}

type local struct {
	defaultOutput OutputFn
}

func (l local) Run(ctx context.Context, label string, script string, opts ...Option) (Result, error) {
	var result Result

	cmdCtx := newContext(opts...)
	if cmdCtx.Stdout == nil && l.defaultOutput != nil {
		cmdCtx.Stdout = l.defaultOutput
	}
	if cmdCtx.Stderr == nil && l.defaultOutput != nil {
		cmdCtx.Stderr = l.defaultOutput
	}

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

	stdout := newStreamWriter(cmdCtx.Stdout)
	stderr := newStreamWriter(cmdCtx.Stderr)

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
