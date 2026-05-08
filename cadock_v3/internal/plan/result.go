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
	Undos      []UndoResult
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

// UndoResult describes the outcome of an undo callback.
type UndoResult struct {
	StepID     string
	StepName   string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Error      string
}

func newStepResult(step StepDef) StepResult {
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

func newUndoResult(step StepDef) UndoResult {
	return UndoResult{
		StepID:    step.ID,
		StepName:  step.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (r *UndoResult) finish(status Status) {
	r.Status = status
	r.FinishedAt = time.Now()
	r.Duration = r.FinishedAt.Sub(r.StartedAt)
}

// HasWarnings reports whether the step produced warnings.
func (r StepResult) HasWarnings() bool {
	return len(r.Warnings) > 0
}
