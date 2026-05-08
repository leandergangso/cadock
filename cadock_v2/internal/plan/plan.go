package plan

import (
	"errors"
	"fmt"
)

// Plan is an ordered list of steps.
type Plan struct {
	Name  string
	Steps []Step
}

// New creates a plan.
func New(name string, steps ...Step) Plan {
	return Plan{Name: name, Steps: steps}
}

// Add appends steps to the plan.
func (plan *Plan) Add(steps ...Step) {
	plan.Steps = append(plan.Steps, steps...)
}

// Validate checks that the plan is runnable.
func (plan Plan) Validate() error {
	var errs []error

	if plan.Name == "" {
		errs = append(errs, errors.New("plan name is required"))
	}

	seen := map[string]bool{}

	for index, step := range plan.Steps {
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
