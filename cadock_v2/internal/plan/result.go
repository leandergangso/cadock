package plan

import "time"

// Status describes the final status of a plan step or action.
type Status string

const (
	StatusRunning  Status = "running"
	StatusSuccess  Status = "success"
	StatusWarning  Status = "warning"
	StatusSkipped  Status = "skipped"
	StatusFailed   Status = "failed"
	StatusCanceled Status = "canceled"
)

// ActionKind describes whether an action is cleanup or rollback.
type ActionKind string

const (
	ActionRollback ActionKind = "rollback"
	ActionCleanup  ActionKind = "cleanup"
)

// PlanResult contains the complete outcome of a plan execution.
type PlanResult struct {
	Name       string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Steps      []StepResult
	Rollbacks  []ActionResult
	Cleanups   []ActionResult
}

// StepResult contains the outcome of one step.
type StepResult struct {
	ID         string
	Name       string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	SkipReason string
	Error      string
	Warnings   []string
	OutputTail []string
}

// ActionResult contains the outcome of a cleanup or rollback function.
type ActionResult struct {
	Kind       ActionKind
	StepID     string
	StepName   string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Error      string
}

func newStepResult(step Step) StepResult {
	return StepResult{
		ID:        step.ID,
		Name:      step.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (result *StepResult) finish(status Status) {
	result.Status = status
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)
}

func newActionResult(kind ActionKind, step Step) ActionResult {
	return ActionResult{
		Kind:      kind,
		StepID:    step.ID,
		StepName:  step.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (result *ActionResult) finish(status Status) {
	result.Status = status
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)
}

// HasWarnings reports whether a step completed with warnings.
func (result StepResult) HasWarnings() bool {
	return len(result.Warnings) > 0
}
