package run

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Local struct{}

// Run executes a script locally with bash by default.
func (l Local) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	var result Result

	cmdCtx := NewContext(opts...)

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

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return result, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return result, err
	}

	err = cmd.Start()
	if err != nil {
		return result, err
	}

	stdoutCh := make(chan streamResult, 1)
	stderrCh := make(chan streamResult, 1)

	go func() {
		text, streamErr := streamReader(stdout, cmdCtx.Stdout)
		stdoutCh <- streamResult{text: text, err: streamErr}
	}()
	go func() {
		text, streamErr := streamReader(stderr, cmdCtx.Stderr)
		stderrCh <- streamResult{text: text, err: streamErr}
	}()

	waitErr := cmd.Wait()
	stdoutResult := <-stdoutCh
	stderrResult := <-stderrCh

	label := cmdCtx.Label
	if label == "" {
		label = "unkown"
	}
	result = Result{
		Target:   "local",
		Label:    label,
		Stdout:   stdoutResult.text,
		Stderr:   stderrResult.text,
		ExitCode: exitCode(waitErr),
	}

	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return result, fmt.Errorf("interrupted")
		}
		return result, ctx.Err()
	}

	err = errors.Join(stdoutResult.err, stderrResult.err)
	if err != nil {
		return result, err
	}
	if waitErr != nil {
		return result, &ExitError{Result: result, Err: waitErr}
	}
	return result, nil
}
