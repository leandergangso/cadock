package plan

import (
	"context"
	"strings"
)

// Step is one executable unit in a plan.
type Step interface {
	ID() string
	Name() string
	Run(ctx context.Context, exec *Execution) error
}

// CleanupStep is implemented by steps that can remove temporary resources.
type CleanupStep interface {
	Cleanup(ctx context.Context, exec *Execution) error
}

// RollbackStep is implemented by steps that can restore user-facing state.
type RollbackStep interface {
	Rollback(ctx context.Context, exec *Execution) error
}

// ConditionalStep is implemented by steps that may be skipped.
type ConditionalStep interface {
	ShouldRun(ctx context.Context, exec *Execution) (bool, string, error)
}

// OptionalStep marks a step as non-fatal.
type OptionalStep interface {
	Optional() bool
}

// StepFunc is the function signature used by FuncStep.
type StepFunc func(ctx context.Context, exec *Execution) error

// ConditionFunc decides whether a step should run.
type ConditionFunc func(ctx context.Context, exec *Execution) (bool, string, error)

// FuncStep is a convenient Step implementation backed by functions.
type FuncStep struct {
	id        string
	name      string
	run       StepFunc
	cleanup   StepFunc
	rollback  StepFunc
	condition ConditionFunc
	optional  bool
}

// StepOption customizes a FuncStep.
type StepOption func(*FuncStep)

// NewStep creates a function-backed step.
func NewStep(id string, name string, run StepFunc, opts ...StepOption) *FuncStep {
	if id == "" {
		id = slug(name)
	}

	if run == nil {
		run = func(context.Context, *Execution) error {
			return nil
		}
	}

	step := &FuncStep{
		id:   id,
		name: name,
		run:  run,
	}

	for _, opt := range opts {
		opt(step)
	}

	return step
}

// WithCleanup registers cleanup logic for a step.
func WithCleanup(fn StepFunc) StepOption {
	return func(s *FuncStep) {
		s.cleanup = fn
	}
}

// WithRollback registers rollback logic for a step.
func WithRollback(fn StepFunc) StepOption {
	return func(s *FuncStep) {
		s.rollback = fn
	}
}

// WithCondition registers a run condition for a step.
func WithCondition(fn ConditionFunc) StepOption {
	return func(s *FuncStep) {
		s.condition = fn
	}
}

// WithOptional marks a step as non-fatal.
func WithOptional() StepOption {
	return func(s *FuncStep) {
		s.optional = true
	}
}

// ID returns the stable step identifier.
func (s *FuncStep) ID() string {
	return s.id
}

// Name returns the user-facing step name.
func (s *FuncStep) Name() string {
	return s.name
}

// Run executes the step.
func (s *FuncStep) Run(ctx context.Context, exec *Execution) error {
	return s.run(ctx, exec)
}

// Cleanup removes temporary resources created by the step.
func (s *FuncStep) Cleanup(ctx context.Context, exec *Execution) error {
	if s.cleanup == nil {
		return nil
	}

	return s.cleanup(ctx, exec)
}

// Rollback restores user-facing state changed by the step.
func (s *FuncStep) Rollback(ctx context.Context, exec *Execution) error {
	if s.rollback == nil {
		return nil
	}

	return s.rollback(ctx, exec)
}

// ShouldRun decides whether the step should run.
func (s *FuncStep) ShouldRun(ctx context.Context, exec *Execution) (bool, string, error) {
	if s.condition == nil {
		return true, "", nil
	}

	return s.condition(ctx, exec)
}

// Optional reports whether a step failure should be treated as a warning.
func (s *FuncStep) Optional() bool {
	return s.optional
}

func slug(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))

	var b strings.Builder
	lastDash := false

	for _, r := range s {
		valid := r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		if valid {
			b.WriteRune(r)
			lastDash = false
			continue
		}

		if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}

	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "step"
	}

	return out
}
