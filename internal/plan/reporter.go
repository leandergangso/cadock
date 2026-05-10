package plan

type Reporter interface {
	PlanStart(plan Plan)
	PlanSuccess(result PlanResult)
	PlanFailure(result PlanResult)

	StepStart(step StepSpec)
	StepOutput(step StepSpec, line string)
	StepWarning(step StepSpec, warning string)
	StepSkipped(step StepSpec, reason string)
	StepSuccess(result StepResult)
	StepFailure(result StepResult)

	RollbackStart(failed StepResult)
	RollbackStepStart(step StepSpec)
	RollbackStepSuccess(result RollbackResult)
	RollbackStepFailure(result RollbackResult)
}

var _ Reporter = NoopReporter{}

type NoopReporter struct{}

func (NoopReporter) PlanStart(Plan)                     {}
func (NoopReporter) PlanSuccess(PlanResult)             {}
func (NoopReporter) PlanFailure(PlanResult)             {}
func (NoopReporter) StepStart(StepSpec)                 {}
func (NoopReporter) StepOutput(StepSpec, string)        {}
func (NoopReporter) StepWarning(StepSpec, string)       {}
func (NoopReporter) StepSkipped(StepSpec, string)       {}
func (NoopReporter) StepSuccess(StepResult)             {}
func (NoopReporter) StepFailure(StepResult)             {}
func (NoopReporter) RollbackStart(StepResult)           {}
func (NoopReporter) RollbackStepStart(StepSpec)         {}
func (NoopReporter) RollbackStepSuccess(RollbackResult) {}
func (NoopReporter) RollbackStepFailure(RollbackResult) {}
