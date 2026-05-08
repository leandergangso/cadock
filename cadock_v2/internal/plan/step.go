package plan

import (
	"context"
	"strings"
)

// Func is the function signature used by step run, cleanup, and rollback handlers.
type Func func(ctx context.Context, exec *Execution) error

// ConditionFunc decides whether a step should run.
type ConditionFunc func(ctx context.Context) (bool, string, error)

// Step is a single ordered unit of work in a plan.
type Step struct {
	ID        string
	Name      string
	Run       Func
	Cleanup   Func
	Rollback  Func
	Condition ConditionFunc
	Optional  bool
}

// StepOption configures a Step.
type StepOption func(*Step)

// NewStep creates a step with a stable id, display name, run function, and options.
func NewStep(id string, name string, run Func, opts ...StepOption) Step {
	if id == "" {
		id = slug(name)
	}

	if run == nil {
		run = func(ctx context.Context, exec *Execution) error {
			return nil
		}
	}

	step := Step{
		ID:   id,
		Name: name,
		Run:  run,
	}

	for _, opt := range opts {
		opt(&step)
	}

	return step
}

// TODO: replace Cleanup and Rollback with WithUndo()
// also do not show in step output if not in use

// WithCleanup adds a cleanup function that runs after failure.
func WithCleanup(cleanup Func) StepOption {
	return func(step *Step) {
		step.Cleanup = cleanup
	}
}

// WithRollback adds a rollback function that runs after failure.
func WithRollback(rollback Func) StepOption {
	return func(step *Step) {
		step.Rollback = rollback
	}
}

// WithCondition adds a condition that can skip the step.
func WithCondition(condition ConditionFunc) StepOption {
	return func(step *Step) {
		step.Condition = condition
	}
}

// WithOptional marks a step as non-fatal. Errors become warnings.
func WithOptional() StepOption {
	return func(step *Step) {
		step.Optional = true
	}
}

func slug(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))

	var builder strings.Builder
	lastDash := false

	for _, item := range value {
		valid := item >= 'a' && item <= 'z' || item >= '0' && item <= '9'
		if valid {
			builder.WriteRune(item)
			lastDash = false
			continue
		}

		if !lastDash {
			builder.WriteRune('-')
			lastDash = true
		}
	}

	out := strings.Trim(builder.String(), "-")
	if out == "" {
		return "step"
	}

	return out
}
