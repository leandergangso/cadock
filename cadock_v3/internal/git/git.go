package git

import (
	"context"
	"errors"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// Git wraps local git commands.
type Git struct {
	Run run.Runner
}

// New creates a Git wrapper using local execution.
func New() Git {
	return Git{Run: run.Local{}}
}

// ShortSHA returns the current short commit SHA.
func (g Git) ShortSHA(ctx context.Context) (string, error) {
	result, err := g.Run.Run(ctx, "git rev-parse --short HEAD", run.WithName("Resolve git SHA"))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Stdout), nil
}

// IsDirty reports whether the working tree has uncommitted changes.
func (g Git) IsDirty(ctx context.Context) (bool, error) {
	result, err := g.Run.Run(ctx, "git status --porcelain", run.WithName("Check git status"))
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(result.Stdout) != "", nil
}

// RequireClean fails if the working tree is dirty.
func (g Git) RequireClean(ctx context.Context) error {
	dirty, err := g.IsDirty(ctx)
	if err != nil {
		return err
	}

	if dirty {
		return errors.New("git working tree is dirty; use --dirty to allow this")
	}

	return nil
}
