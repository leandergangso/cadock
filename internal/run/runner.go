package run

import "context"

// Runner executes shell scripts either locally or over SSH.
type Runner interface {
	Run(ctx context.Context, script string, opts ...Option) (Result, error)
}
