package run

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func runScript(ctx context.Context, command []string, script string, label string, output OutputFn) (Result, error) {
	var result Result

	if script == "" {
		return result, fmt.Errorf("script is empty")
	}
	script = "set -euo pipefail\n" + script + "\n"

	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}

	if len(command) == 0 {
		return result, fmt.Errorf("command is empty")
	}

	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin = strings.NewReader(script)

	stdout := newStreamWriter(output)
	stderr := newStreamWriter(output)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	errCh := make(chan error, 1)
	go func() {
		errCh <- cmd.Run()
	}()

	var err error
	select {
	case err = <-errCh:
		stdout.Flush()
		stderr.Flush()
	case <-ctx.Done():
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return result, ErrInterrupted
	}

	result = Result{
		Label:     label,
		StdoutRaw: stdout.Text(),
		StderrRaw: stderr.Text(),
		ExitCode:  exitCode(err),
	}
	if err == nil {
		return result, nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return result, ErrInterrupted
	}
	return result, &ExitError{Result: result, Err: err}
}
