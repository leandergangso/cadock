package plan

import (
	"context"
	"strings"
	"time"
)

// Func is the executable function for a plan step.
type Func func(ctx Context) error

// ConditionFunc decides whether a step should run.
type ConditionFunc func(ctx context.Context) (bool, string, error)

// Step describes one unit of work in a plan.
type StepDef struct {
	ID        string
	Name      string
	Run       Func
	Undo      Func
	Condition ConditionFunc
	Optional  bool
	Timeout   time.Duration
}

// Step creates one plan step.
func Step(id string, name string, run Func, opts ...Option) StepDef {
	if id == "" {
		id = slug(name)
	}

	if run == nil {
		run = func(ctx Context) error {
			return nil
		}
	}

	step := StepDef{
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
type Option func(*StepDef)

// Undo registers work to run in reverse order if the plan fails.
func Undo(fn Func) Option {
	return func(step *StepDef) {
		step.Undo = fn
	}
}

// When registers a condition for running the step.
func When(fn ConditionFunc) Option {
	return func(step *StepDef) {
		step.Condition = fn
	}
}

// Optional marks a step as non-fatal.
func Optional() Option {
	return func(step *StepDef) {
		step.Optional = true
	}
}

// Timeout sets a per-step timeout.
func Timeout(duration time.Duration) Option {
	return func(step *StepDef) {
		step.Timeout = duration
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
