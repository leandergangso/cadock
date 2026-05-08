package remotenew

import (
	"maps"
	"io"
	"time"
)

type Command struct {
	Name       string
	Script     string
	WorkingDir string
	Sensitive  bool
	Env        map[string]string
	Timeout    time.Duration
	Stdout     io.Writer
	Stderr     io.Writer
	Stdin      []byte
}

type Option func(*Command)

func WithName(name string) Option {
	return func(c *Command) {
		c.Name = name
	}
}

func WithStdin(stdin []byte) Option {
	return func(c *Command) {
		c.Stdin = stdin
	}
}

func WithSensitive() Option {
	return func(c *Command) {
		c.Sensitive = true
	}
}

func WithEnv(env map[string]string) Option {
	return func(c *Command) {
		if c.Env == nil {
			c.Env = map[string]string{}
		}
		maps.Copy(c.Env, env)
	}
}

func WithWorkingDir(dir string) Option {
	return func(c *Command) {
		c.WorkingDir = dir
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Command) {
		c.Timeout = timeout
	}
}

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
