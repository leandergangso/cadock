package engine

import (
	"context"

	"github.com/leandergangso/cadock/internal/plan"
)

// Engine coordinates deploy, bootstrap, and demo plans.
type Engine struct {
	Reporter plan.Reporter
}

// New creates an engine using the given plan reporter.
func New(reporter plan.Reporter) Engine {
	return Engine{Reporter: reporter}
}

// execute runs a plan using Cadock's default plan behavior.
func (engine Engine) execute(ctx context.Context, p plan.Plan) error {
	executor := plan.NewExecutor(
		plan.WithReporter(engine.Reporter),
		plan.WithMaxOutputLines(80),
	)

	_, err := executor.Execute(ctx, p)
	return err
}
