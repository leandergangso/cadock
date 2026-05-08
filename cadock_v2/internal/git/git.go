package git

import (
	"context"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// Client wraps local git commands.
type Client struct {
	Runner run.Local
}

// New creates a git client using local execution.
func New() Client {
	return Client{Runner: run.Local{}}
}

// ShortSHA returns the current short commit SHA.
func (client Client) ShortSHA(ctx context.Context) (string, error) {
	result, err := client.Runner.Run(ctx, "git rev-parse --short HEAD", run.WithName("Read git SHA"))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Stdout), nil
}

// IsDirty reports whether the working tree has uncommitted changes.
func (client Client) IsDirty(ctx context.Context) (bool, error) {
	result, err := client.Runner.Run(ctx, "git status --porcelain", run.WithName("Check git status"))
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(result.Stdout) != "", nil
}
