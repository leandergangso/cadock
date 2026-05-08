package run

import (
	"time"
)

// StdFunc receives command output line by line.
type StdFunc func(line string)

// Context describes how a command should be executed.
type Context struct {
	Timeout time.Duration
	StdOut  StdFunc
	ErrOut  StdFunc
}

// Option mutates command execution context.
type Option func(*Context)

// NewContext creates a command execution context from options.
func NewContext(opts ...Option) Context {
	var ctx Context
	for _, opt := range opts {
		opt(&ctx)
	}
	return ctx
}

// WithTimeout sets the maximum runtime for the command.
func WithTimeout(timeout time.Duration) Option {
	return func(ctx *Context) {
		ctx.Timeout = timeout
	}
}

// WithOutput receives stdout line by line.
func WithOutput(output StdFunc) Option {
	return func(ctx *Context) {
		ctx.StdOut = output
	}
}

// WithErrorOutput receives stderr line by line.
func WithErrorOutput(output StdFunc) Option {
	return func(ctx *Context) {
		ctx.ErrOut = output
	}
}
