package remotenew

import "context"

type Runner interface {
	Run(ctx context.Context, script string, opts ...Option) (Result, error)
}

type Factory interface {
	Runner(host Host) Runner
}
