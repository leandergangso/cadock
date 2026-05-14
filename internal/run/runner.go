package run

import (
	"context"
	"time"
)

// Runner executes shell scripts either locally or over SSH.
type Runner interface {
	Run(ctx context.Context, label string, script string, opts ...Option) (Result, error)
}

type OutputFn func(line string)
type Option func(*commandCtx)

type commandCtx struct {
	Timeout time.Duration
	Stdout  OutputFn
	Stderr  OutputFn
}

func newContext(opts ...Option) commandCtx {
	var ctx commandCtx
	for _, opt := range opts {
		opt(&ctx)
	}
	return ctx
}

func WithTimeout(timeout time.Duration) Option {
	return func(ctx *commandCtx) {
		ctx.Timeout = timeout
	}
}

func WithOutput(output OutputFn) Option {
	return func(ctx *commandCtx) {
		ctx.Stdout = output
		ctx.Stderr = output
	}
}
