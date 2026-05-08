package run

import (
	"io"
	"maps"
	"time"
)

// OutputFunc receives command output line by line.
type OutputFunc func(line string)

// Context describes how a command should be executed.
type Context struct {
	Name        string
	Stdin       []byte
	Sensitive   bool
	Env         map[string]string
	Dir         string
	Timeout     time.Duration
	Output      OutputFunc
	ErrorOutput OutputFunc
	Stdout      io.Writer
	Stderr      io.Writer
}

// Option mutates command execution context.
type Option func(*Context)

// NewContext creates a command execution context from options.
func NewContext(opts ...Option) Context {
	ctx := Context{
		Env: map[string]string{},
	}

	for _, opt := range opts {
		opt(&ctx)
	}

	return ctx
}

// WithName sets a human-readable command name.
func WithName(name string) Option {
	return func(ctx *Context) {
		ctx.Name = name
	}
}

// WithStdin sends bytes to the command over stdin.
func WithStdin(stdin []byte) Option {
	return func(ctx *Context) {
		ctx.Stdin = stdin
	}
}

// WithSensitive marks the command as sensitive.
func WithSensitive() Option {
	return func(ctx *Context) {
		ctx.Sensitive = true
	}
}

// WithEnv adds environment variables for the command.
func WithEnv(env map[string]string) Option {
	return func(ctx *Context) {
		if ctx.Env == nil {
			ctx.Env = map[string]string{}
		}

		maps.Copy(ctx.Env, env)
	}
}

// WithDir sets the working directory.
func WithDir(dir string) Option {
	return func(ctx *Context) {
		ctx.Dir = dir
	}
}

// WithTimeout sets the maximum runtime for the command.
func WithTimeout(timeout time.Duration) Option {
	return func(ctx *Context) {
		ctx.Timeout = timeout
	}
}

// WithOutput receives stdout line by line.
func WithOutput(output OutputFunc) Option {
	return func(ctx *Context) {
		ctx.Output = output
	}
}

// WithErrorOutput receives stderr line by line.
func WithErrorOutput(output OutputFunc) Option {
	return func(ctx *Context) {
		ctx.ErrorOutput = output
	}
}

// WithWriters streams raw stdout and stderr to writers.
func WithWriters(stdout io.Writer, stderr io.Writer) Option {
	return func(ctx *Context) {
		ctx.Stdout = stdout
		ctx.Stderr = stderr
	}
}
