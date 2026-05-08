package plan

import (
	"context"
	"strings"
)

type Step interface {
	ID() string
	Name() string
	Run(ctx context.Context, exec *Execution) error
}

type CleanupStep interface {
	Cleanup(ctx context.Context, exec *Execution) error
}

type RollbackStep interface {
	Rollback(ctx context.Context, exec *Execution) error
}

type ConditionalStep interface {
	ShouldRun(ctx context.Context, exec *Execution) (bool, string, error)
}

type OptionalStep interface {
	Optional() bool
}

type StepFunc func(ctx context.Context, exec *Execution) error

type ConditionFunc func(ctx context.Context, exec *Execution) (bool, string, error)

type FuncStep struct {
	id        string
	name      string
	run       StepFunc
	cleanup   StepFunc
	rollback  StepFunc
	condition ConditionFunc
	optional  bool
}

type StepOption func(*FuncStep)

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

func WithCleanup(fn StepFunc) StepOption {
	return func(s *FuncStep) {
		s.cleanup = fn
	}
}

func WithRollback(fn StepFunc) StepOption {
	return func(s *FuncStep) {
		s.rollback = fn
	}
}

func WithCondition(fn ConditionFunc) StepOption {
	return func(s *FuncStep) {
		s.condition = fn
	}
}

func WithOptional() StepOption {
	return func(s *FuncStep) {
		s.optional = true
	}
}

func (s *FuncStep) ID() string {
	return s.id
}

func (s *FuncStep) Name() string {
	return s.name
}

func (s *FuncStep) Run(ctx context.Context, exec *Execution) error {
	return s.run(ctx, exec)
}

func (s *FuncStep) Cleanup(ctx context.Context, exec *Execution) error {
	if s.cleanup == nil {
		return nil
	}

	return s.cleanup(ctx, exec)
}

func (s *FuncStep) Rollback(ctx context.Context, exec *Execution) error {
	if s.rollback == nil {
		return nil
	}

	return s.rollback(ctx, exec)
}

func (s *FuncStep) ShouldRun(ctx context.Context, exec *Execution) (bool, string, error) {
	if s.condition == nil {
		return true, "", nil
	}

	return s.condition(ctx, exec)
}

func (s *FuncStep) Optional() bool {
	return s.optional
}

func slug(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))

	var b strings.Builder
	lastDash := false

	for _, r := range s {
		valid := r >= 'a' && r <= 'z' ||
			r >= '0' && r <= '9'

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
