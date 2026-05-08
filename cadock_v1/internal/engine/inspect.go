package engine

import (
	"context"

	"github.com/leandergangso/cadock/internal/plan"
)

// SimpleCommandPlan builds a plan that currently acts as a clear placeholder.
func (e *Engine) SimpleCommandPlan(name string, message string) plan.Plan {
	return plan.New(name, plan.NewStep("not-implemented", message, func(ctx context.Context, exec *plan.Execution) error {
		exec.Warn(ctx, "this command scaffold is present, but the full behavior has not been implemented yet")
		return nil
	}, plan.WithOptional()))
}
