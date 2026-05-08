package plan

import "time"

type Status string

const (
	StatusPending  Status = "pending"
	StatusRunning  Status = "running"
	StatusSuccess  Status = "success"
	StatusWarning  Status = "warning"
	StatusSkipped  Status = "skipped"
	StatusFailed   Status = "failed"
	StatusCanceled Status = "canceled"
)

type ActionKind string

const (
	ActionRollback ActionKind = "rollback"
	ActionCleanup  ActionKind = "cleanup"
)

type PlanResult struct {
	Name       string
	Status     Status
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration

	Steps     []StepResult
	Rollbacks []ActionResult
	Cleanups  []ActionResult
}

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
		ID:        step.ID(),
		Name:      step.Name(),
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (r *StepResult) finish(status Status) {
	r.Status = status
	r.FinishedAt = time.Now()
	r.Duration = r.FinishedAt.Sub(r.StartedAt)
}

func newActionResult(kind ActionKind, step Step) ActionResult {
	return ActionResult{
		Kind:      kind,
		StepID:    step.ID(),
		StepName:  step.Name(),
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}
}

func (r *ActionResult) finish(status Status) {
	r.Status = status
	r.FinishedAt = time.Now()
	r.Duration = r.FinishedAt.Sub(r.StartedAt)
}
