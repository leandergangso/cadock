package git

import (
	"context"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

type Git struct {
	runner run.Runner
}

func New(runner run.Runner) Git {
	return Git{runner}
}

func (g Git) ShortSHA(ctx context.Context) (string, error) {
	result, err := g.runner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (g Git) IsDirty(ctx context.Context) (bool, error) {
	result, err := g.runner.Run(ctx, "git is dirty", "git status --porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(result.Stdout) != "", nil
}
