package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// ShortSHA returns the current git commit short SHA.
func ShortSHA(ctx context.Context) (string, error) {
	result, err := run(ctx, "git", "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result), nil
}

// IsDirty reports whether the current git working tree has changes.
func IsDirty(ctx context.Context) (bool, error) {
	result, err := run(ctx, "git", "status", "--porcelain")
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(result) != "", nil
}

// Root returns the git repository root.
func Root(ctx context.Context) (string, error) {
	result, err := run(ctx, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result), nil
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}
