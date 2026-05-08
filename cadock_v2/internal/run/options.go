package run

import (
	"maps"
	"context"
	"io"
	"time"
)

// TODO: add WithOutput(func(line string))

// Runner is the small shared interface implemented by local and SSH runners.
// It is intentionally tiny because command execution is one of the few real seams in Cadock.
type Runner interface {
	Run(ctx context.Context, script string, opts ...Option) (Result, error)
}

// Command contains normalized execution options used by Local and SSH.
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

// Option configures command execution.
type Option func(*Command)

// WithName sets a human-readable command name for logs and errors.
func WithName(name string) Option {
	return func(command *Command) {
		command.Name = name
	}
}

// WithStdin sends stdin to the command without putting sensitive data in argv.
func WithStdin(stdin []byte) Option {
	return func(command *Command) {
		command.Stdin = stdin
	}
}

// WithSensitive marks a command as sensitive so callers can avoid logging details.
func WithSensitive() Option {
	return func(command *Command) {
		command.Sensitive = true
	}
}

// WithEnv exports environment variables before running the script.
func WithEnv(env map[string]string) Option {
	return func(command *Command) {
		if command.Env == nil {
			command.Env = map[string]string{}
		}
		maps.Copy(command.Env, env)
	}
}

// WithWorkingDir changes directory before running the script.
func WithWorkingDir(dir string) Option {
	return func(command *Command) {
		command.WorkingDir = dir
	}
}

// WithTimeout sets a timeout for the command.
func WithTimeout(timeout time.Duration) Option {
	return func(command *Command) {
		command.Timeout = timeout
	}
}

// WithStream writes command output to the given streams while also capturing it.
func WithStream(stdout io.Writer, stderr io.Writer) Option {
	return func(command *Command) {
		command.Stdout = stdout
		command.Stderr = stderr
	}
}

func newCommand(script string, opts ...Option) Command {
	command := Command{Script: script}

	for _, opt := range opts {
		opt(&command)
	}

	return command
}
