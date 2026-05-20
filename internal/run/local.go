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

func (l *Local) Run(ctx context.Context, label string, script string, opts ...Option) (Result, error) {
	var result Result

	cmdCtx := newContext(opts...)

	if cmdCtx.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cmdCtx.Timeout)
		defer cancel()
	}

	script, err := normalizeScript(script)
	if err != nil {
		return result, err
	}

	output := l.output
	if cmdCtx.hasOutput {
		output = cmdCtx.Output
	}

	proc, err := StartCommand(ctx, CommandSpec{
		Program: "bash",
		Args:    []string{"-s"},
		Stdin:   strings.NewReader(script),
		Output:  output,
		Label:   label,
		Target:  "local",
	})
	if err != nil {
		return result, err
	}

	result, err = proc.Wait()
	return result, err
}
