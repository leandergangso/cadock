package run

import (
	"time"
)

type StdFunc func(line string)

type Context struct {
	Label   string
	Timeout time.Duration
	Stdout  StdFunc
	Stderr  StdFunc
}

type Option func(*Context)

func NewContext(opts ...Option) Context {
	var ctx Context
	for _, opt := range opts {
		opt(&ctx)
	}
	return ctx
}

func WithLabel(label string) Option {
	return func(ctx *Context) {
		ctx.Label = label
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(ctx *Context) {
		ctx.Timeout = timeout
	}
}

func WithOutput(output StdFunc) Option {
	return func(ctx *Context) {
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
