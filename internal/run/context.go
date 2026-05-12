package run

import (
	"time"
)

type OutputFn func(line string)
type Option func(*commandCtx)

type commandCtx struct {
	Timeout time.Duration
	Label   string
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

func WithLabel(label string) Option {
	return func(ctx *commandCtx) {
		ctx.Label = label
	}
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

//func WithOutput(output StdFunc) Option {
//	return func(ctx *Context) {
//		ctx.Stdout = output
//	}
//}
//
//func WithErrorOutput(output StdFunc) Option {
//	return func(ctx *Context) {
//		ctx.Stderr = output
//	}
//}
