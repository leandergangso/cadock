package run

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func normalizeScript(script string) (string, error) {
	script = strings.TrimSpace(script)
	if script == "" {
		return "", fmt.Errorf("script is empty")
	}
	return "set -euo pipefail\n" + script + "\n", nil
}

// NOTE: dont like how this func arguments are structured. its too weird as both requires 'bash -s' to be used with only 'ssh' is something used or not.
// that separation could perhpas be handled outside of this func???
func runScript(ctx context.Context, program string, args []string, script string, label string, output OutputFn) (Result, error) {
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
		Label:     label,
		StdoutRaw: stdout.Text(),
		StderrRaw: stderr.Text(),
		ExitCode:  exitCode(err),
	}
	if err == nil {
		return result, nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return result, fmt.Errorf("interrupted")
	}
	return result, &ExitError{Result: result, Err: err}
}
