package run

import (
	"context"
)

func NewLocal(output OutputFn) *Local {
	return &Local{
		output: output,
	}
}

type Local struct {
	output OutputFn
}

func (l *Local) Run(ctx context.Context, label string, script string) (Result, error) {
	return runScript(ctx, label, "local", "bash", []string{"-s"}, script, l.output)
}

func (l *Local) RunSilent(ctx context.Context, label string, script string) (Result, error) {
	return runScript(ctx, label, "local", "bash", []string{"-s"}, script, nil)
}
