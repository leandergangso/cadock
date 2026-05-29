package run

import (
	"context"
	"errors"
	"strings"
)

type Runner interface {
	Run(ctx context.Context, label string, script string) (Result, error)
}

type OutputFn func(line string)

var ErrInterrupted = errors.New("interrupted")

func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func ShellJoin(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, ShellQuote(arg))
	}
	return strings.Join(quoted, " ")
}
