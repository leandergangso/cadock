package plan

import (
	"context"
	"time"
)

// Func is the executable function for a plan step.
type Func func(ctx Context) error

// ConditionFunc decides whether a step should run.
type ConditionFunc func(ctx context.Context) (bool, string, error)

// StepSpec describes one unit of work in a plan.
type StepSpec struct {
	ID        string
	Name      string
	Run       Func
	Rollback  Func
	Condition ConditionFunc
	Optional  bool
	Timeout   time.Duration
}

// Step creates one plan step.
func Step(id string, name string, run Func, opts ...Option) StepSpec {
	step := StepSpec{
		ID:   id,
		Name: name,
		Run:  run,
	}
	for _, opt := range opts {
		opt(&step)
	}
	return step
}

// Option mutates a step.
type Option func(*StepSpec)

// WithRollback registers work to run in reverse order if the plan fails.
func WithRollback(fn Func) Option {
	return func(step *StepSpec) {
		step.Rollback = fn
	}
}

// WithCondition registers a condition for running the step.
func WithCondition(fn ConditionFunc) Option {
	return func(step *StepSpec) {
		step.Condition = fn
	}
}

// WithOptional marks a step as non-fatal.
func WithOptional() Option {
	return func(step *StepSpec) {
		step.Optional = true
	}
}

// WithTimeout sets a per-step timeout.
func WithTimeout(duration time.Duration) Option {
	return func(step *StepSpec) {
		step.Timeout = duration
	}
}
