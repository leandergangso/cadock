package remote

import (
	"io"
	"maps"
	"time"
)

// Command is the normalized command sent to a Runner.
type Command struct {
	Name       string
	Script     string
	Stdin      []byte
	Sensitive  bool
	Env        map[string]string
	WorkingDir string
	Timeout    time.Duration
	Stdout     io.Writer
	Stderr     io.Writer
}

// Option customizes a command.
type Option func(*Command)

// WithName sets the user-facing command name.
func WithName(name string) Option {
	return func(c *Command) {
		c.Name = name
	}
}

// WithStdin passes bytes to the command over stdin.
func WithStdin(stdin []byte) Option {
	return func(c *Command) {
		c.Stdin = stdin
	}
}

// WithSensitive marks command input/output as sensitive for callers.
func WithSensitive() Option {
	return func(c *Command) {
		c.Sensitive = true
	}
}

// WithEnv sets environment variables for the remote script.
func WithEnv(env map[string]string) Option {
	return func(c *Command) {
		if c.Env == nil {
			c.Env = map[string]string{}
		}

		maps.Copy(c.Env, env)
	}
}

// WithWorkingDir changes directory before running the script.
func WithWorkingDir(dir string) Option {
	return func(c *Command) {
		c.WorkingDir = dir
	}
}

// WithTimeout sets a command-specific timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Command) {
		c.Timeout = timeout
	}
}

// WithStream streams stdout and stderr while also capturing them.
func WithStream(stdout, stderr io.Writer) Option {
	return func(c *Command) {
		c.Stdout = stdout
		c.Stderr = stderr
	}
}

func newCommand(script string, opts ...Option) Command {
	cmd := Command{
		Script: script,
	}

	for _, opt := range opts {
		opt(&cmd)
	}

	return cmd
}
