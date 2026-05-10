package plan

import "time"

// Status describes plan or step status.
type Status string

const (
	StatusRunning  Status = "running"
	StatusSuccess  Status = "success"
	StatusWarning  Status = "warning"
	StatusSkipped  Status = "skipped"
	StatusFailed   Status = "failed"
	StatusCanceled Status = "canceled"
)

// PlanResult describes the outcome of a plan.
type PlanResult struct {
	Name       string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Steps      []StepResult
	Rollbacks  []RollbackResult
}

// StepResult describes the outcome of a step.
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

// RollbackResult describes the outcome of an undo callback.
type RollbackResult struct {
	StepID     string
	StepName   string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Error      string
}

func newStepResult(step StepSpec) StepResult {
	return StepResult{
		ID:        step.ID,
		Name:      step.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (r *StepResult) finish(status Status) {
	r.Status = status
	r.FinishedAt = time.Now()
	r.Duration = r.FinishedAt.Sub(r.StartedAt)
}

func newRollbackResult(step StepSpec) RollbackResult {
	return RollbackResult{
		StepID:    step.ID,
		StepName:  step.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (r *RollbackResult) finish(status Status) {
	r.Status = status
	r.FinishedAt = time.Now()
	r.Duration = r.FinishedAt.Sub(r.StartedAt)
}

// HasWarnings reports whether the step produced warnings.
func (r StepResult) HasWarnings() bool {
	return len(r.Warnings) > 0
}
