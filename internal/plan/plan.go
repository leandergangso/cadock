package plan

import (
	"errors"
	"fmt"
)

// Plan is an ordered list of steps.
type Plan struct {
	Name  string
	Steps []StepDef
}

// New creates a plan.
func New(name string, steps ...StepDef) Plan {
	return Plan{
		Name:  name,
		Steps: steps,
	}
}

// Add appends steps to the plan.
func (p *Plan) Add(steps ...StepDef) {
	p.Steps = append(p.Steps, steps...)
}

// Validate checks for basic plan shape errors.
func (p Plan) Validate() error {
	var errs []error

	if p.Name == "" {
		errs = append(errs, errors.New("plan name is required"))
	}

	seen := map[string]bool{}

	for index, step := range p.Steps {
		if step.ID == "" {
			errs = append(errs, fmt.Errorf("step %d has empty id", index))
		}

		if step.Name == "" {
			errs = append(errs, fmt.Errorf("step %q has empty name", step.ID))
		}

		if seen[step.ID] {
			errs = append(errs, fmt.Errorf("duplicate step id %q", step.ID))
		}

		seen[step.ID] = true
	}

	return errors.Join(errs...)
}
