package plan

import (
	"errors"
	"fmt"
)

type Plan struct {
	Name     string
	Steps    []Step
	Metadata map[string]string
}

func New(name string, steps ...Step) Plan {
	return Plan{
		Name:  name,
		Steps: steps,
	}
}

func (p *Plan) Add(steps ...Step) {
	p.Steps = append(p.Steps, steps...)
}

func (p Plan) Validate() error {
	var errs []error

	if p.Name == "" {
		errs = append(errs, errors.New("plan name is required"))
	}

	seen := map[string]bool{}

	for i, step := range p.Steps {
		if step == nil {
			errs = append(errs, fmt.Errorf("step %d is nil", i))
			continue
		}

		if step.ID() == "" {
			errs = append(errs, fmt.Errorf("step %d has empty id", i))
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
