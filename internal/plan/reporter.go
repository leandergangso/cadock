package plan

import "context"

// Reporter receives plan execution events.
type Reporter interface {
	PlanStart(ctx context.Context, plan Plan)
	StepStart(ctx context.Context, step StepDef)
	StepOutput(ctx context.Context, step StepDef, line string)
	StepWarning(ctx context.Context, step StepDef, warning string)
	StepSkipped(ctx context.Context, step StepDef, reason string)
	StepSuccess(ctx context.Context, result StepResult)
	StepFailure(ctx context.Context, result StepResult)
	UndoStart(ctx context.Context, failed StepResult)
	UndoStepStart(ctx context.Context, step StepDef)
	UndoStepSuccess(ctx context.Context, result UndoResult)
	UndoStepFailure(ctx context.Context, result UndoResult)
	PlanSuccess(ctx context.Context, result PlanResult)
	PlanFailure(ctx context.Context, result PlanResult)
}

// NoopReporter ignores all plan events.
type NoopReporter struct{}

func (NoopReporter) PlanStart(context.Context, Plan)              {}
func (NoopReporter) StepStart(context.Context, StepDef)           {}
func (NoopReporter) StepOutput(context.Context, StepDef, string)  {}
func (NoopReporter) StepWarning(context.Context, StepDef, string) {}
func (NoopReporter) StepSkipped(context.Context, StepDef, string) {}
func (NoopReporter) StepSuccess(context.Context, StepResult)      {}
func (NoopReporter) StepFailure(context.Context, StepResult)      {}
func (NoopReporter) UndoStart(context.Context, StepResult)        {}
func (NoopReporter) UndoStepStart(context.Context, StepDef)       {}
func (NoopReporter) UndoStepSuccess(context.Context, UndoResult)  {}
func (NoopReporter) UndoStepFailure(context.Context, UndoResult)  {}
func (NoopReporter) PlanSuccess(context.Context, PlanResult)      {}
func (NoopReporter) PlanFailure(context.Context, PlanResult)      {}
