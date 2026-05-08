package plan

import (
	"errors"
	"fmt"
)

// Plan describes a named sequence of steps.
type Plan struct {
	Name     string
	Steps    []Step
	Metadata map[string]string
}

// New creates a plan with a name and optional initial steps.
func New(name string, steps ...Step) Plan {
	return Plan{
		Name:  name,
		Steps: steps,
	}
}

// Add appends steps to the plan.
func (p *Plan) Add(steps ...Step) {
	p.Steps = append(p.Steps, steps...)
}

// Validate checks that the plan can be executed safely.
func (p Plan) Validate() error {
	var errs []error

	if p.Name == "" {
		errs = append(errs, errors.New("plan name is required"))
	}

	seen := map[string]bool{}

	for index, step := range p.Steps {
		if step == nil {
			errs = append(errs, fmt.Errorf("step %d is nil", index))
			continue
		}

		if step.ID() == "" {
			errs = append(errs, fmt.Errorf("step %d has empty id", index))
		}

		if step.Name() == "" {
			errs = append(errs, fmt.Errorf("step %q has empty name", step.ID()))
		}

		if seen[step.ID()] {
			errs = append(errs, fmt.Errorf("duplicate step id %q", step.ID()))
		}

		seen[step.ID()] = true
	}

	return errors.Join(errs...)
}
