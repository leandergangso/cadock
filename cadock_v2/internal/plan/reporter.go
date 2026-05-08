package plan

import "context"

// Reporter receives plan execution events. UI implementations should live outside this package.
type Reporter interface {
	PlanStart(ctx context.Context, plan Plan)
	StepStart(ctx context.Context, step Step)
	StepOutput(ctx context.Context, step Step, line string)
	StepWarning(ctx context.Context, step Step, warning string)
	StepSkipped(ctx context.Context, step Step, reason string)
	StepSuccess(ctx context.Context, result StepResult)
	StepFailure(ctx context.Context, result StepResult)
	RollbackStart(ctx context.Context, failed StepResult)
	RollbackStepStart(ctx context.Context, step Step)
	RollbackStepSuccess(ctx context.Context, result ActionResult)
	RollbackStepFailure(ctx context.Context, result ActionResult)
	CleanupStart(ctx context.Context, failed StepResult)
	CleanupStepStart(ctx context.Context, step Step)
	CleanupStepSuccess(ctx context.Context, result ActionResult)
	CleanupStepFailure(ctx context.Context, result ActionResult)
	PlanSuccess(ctx context.Context, result PlanResult)
	PlanFailure(ctx context.Context, result PlanResult)
}

// NoopReporter discards all events.
type NoopReporter struct{}

func (NoopReporter) PlanStart(context.Context, Plan)                   {}
func (NoopReporter) StepStart(context.Context, Step)                   {}
func (NoopReporter) StepOutput(context.Context, Step, string)          {}
func (NoopReporter) StepWarning(context.Context, Step, string)         {}
func (NoopReporter) StepSkipped(context.Context, Step, string)         {}
func (NoopReporter) StepSuccess(context.Context, StepResult)           {}
func (NoopReporter) StepFailure(context.Context, StepResult)           {}
func (NoopReporter) RollbackStart(context.Context, StepResult)         {}
func (NoopReporter) RollbackStepStart(context.Context, Step)           {}
func (NoopReporter) RollbackStepSuccess(context.Context, ActionResult) {}
func (NoopReporter) RollbackStepFailure(context.Context, ActionResult) {}
func (NoopReporter) CleanupStart(context.Context, StepResult)          {}
func (NoopReporter) CleanupStepStart(context.Context, Step)            {}
func (NoopReporter) CleanupStepSuccess(context.Context, ActionResult)  {}
func (NoopReporter) CleanupStepFailure(context.Context, ActionResult)  {}
func (NoopReporter) PlanSuccess(context.Context, PlanResult)           {}
func (NoopReporter) PlanFailure(context.Context, PlanResult)           {}
