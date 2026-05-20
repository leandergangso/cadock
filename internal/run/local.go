package run

import (
	"context"
	"strings"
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
	var result Result

	script, err := normalizeScript(script)
	if err != nil {
		return result, err
	}

	proc, err := StartCommand(ctx, CommandSpec{
		Program: "bash",
		Args:    []string{"-s"},
		Stdin:   strings.NewReader(script),
		Output:  l.output,
		Label:   label,
		Target:  "local",
	})
	if err != nil {
		return result, err
	}

	return proc.Wait()
}

func (l *Local) RunSilent(ctx context.Context, label string, script string) (Result, error) {
	var result Result

	script, err := normalizeScript(script)
	if err != nil {
		return result, err
	}

	proc, err := StartCommand(ctx, CommandSpec{
		Program: "bash",
		Args:    []string{"-s"},
		Stdin:   strings.NewReader(script),
		Output:  nil,
		Label:   label,
		Target:  "local",
	})
	if err != nil {
		return result, err
	}

	return proc.Wait()
}
