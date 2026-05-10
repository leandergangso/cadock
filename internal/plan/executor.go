package plan

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// ExecutionError wraps a failed plan result.
type ExecutionError struct {
	Result PlanResult
	Cause  error
}

// Error returns a human-readable plan failure.
func (e *ExecutionError) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("plan %q failed", e.Result.Name)
	}
	return fmt.Sprintf("plan %q failed:\n%v", e.Result.Name, e.Cause)
}

// Unwrap returns the underlying cause.
func (e *ExecutionError) Unwrap() error {
	return e.Cause
}

// NewExecutor creates an executor.
func NewExecutor(reporter Reporter) Executor {
	if reporter == nil {
		reporter = NoopReporter{}
	}
	return Executor{
		Reporter:       reporter,
		MaxOutputLines: 100,
	}
}

// Executor runs a plan.
type Executor struct {
	Reporter       Reporter
	MaxOutputLines int
}

// Execute runs every step in order and undoes completed work on failure.
func (e Executor) Execute(ctx context.Context, p Plan) (PlanResult, error) {
	result := PlanResult{
		Name:      p.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}

	err := p.Validate()
	if err != nil {
		result.Status = StatusFailed
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
		e.Reporter.PlanFailure(result)
		return result, &ExecutionError{Result: result, Cause: err}
	}

	e.Reporter.PlanStart(p)

	completed := []StepSpec{}

	for _, step := range p.Steps {
		err = ctx.Err()
		if err != nil {
			failed := newStepResult(step)
			failed.Error = err.Error()
			failed.finish(StatusCanceled)
			result.Steps = append(result.Steps, failed)

			rollbackErr := e.runRollbacks(ctx, &result, completed, step, failed)
			result.Status = StatusCanceled
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			e.Reporter.PlanFailure(result)

			return result, &ExecutionError{Result: result, Cause: errors.Join(err, rollbackErr)}
		}

		shouldRun, reason, err := e.shouldRun(ctx, step)
		if err != nil {
			failed := newStepResult(step)
			failed.Error = err.Error()
			failed.finish(StatusFailed)
			result.Steps = append(result.Steps, failed)
			e.Reporter.StepFailure(failed)

			rollbackErr := e.runRollbacks(ctx, &result, completed, step, failed)
			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			e.Reporter.PlanFailure(result)

			return result, &ExecutionError{Result: result, Cause: errors.Join(err, rollbackErr)}
		}

		if !shouldRun {
			skipped := newStepResult(step)
			skipped.SkipReason = reason
			skipped.finish(StatusSkipped)
			result.Steps = append(result.Steps, skipped)
			e.Reporter.StepSkipped(step, reason)
			continue
		}

		stepResult, err := e.runStep(ctx, step)
		result.Steps = append(result.Steps, stepResult)

		if err != nil {
			if step.Optional {
				e.Reporter.StepWarning(step, err.Error())
				e.Reporter.StepSuccess(stepResult)
				continue
			}

			e.Reporter.StepFailure(stepResult)

			rollbackErr := e.runRollbacks(ctx, &result, completed, step, stepResult)
			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			e.Reporter.PlanFailure(result)

			return result, &ExecutionError{Result: result, Cause: errors.Join(err, rollbackErr)}
		}

		completed = append(completed, step)
		e.Reporter.StepSuccess(stepResult)
	}

	result.Status = StatusSuccess
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)
	e.Reporter.PlanSuccess(result)

	return result, nil
}

func (e Executor) shouldRun(ctx context.Context, step StepSpec) (bool, string, error) {
	if step.Condition == nil {
		return true, "", nil
	}
	return step.Condition(ctx)
}

func (e Executor) runStep(ctx context.Context, step StepSpec) (StepResult, error) {
	result := newStepResult(step)

	stepCtx := ctx
	if step.Timeout > 0 {
		var cancel context.CancelFunc
		stepCtx, cancel = context.WithTimeout(ctx, step.Timeout)
		defer cancel()
	}

	planContext := Context{
		Context: stepCtx,
		output: func(line string) {
			result.OutputTail = append(result.OutputTail, line)
			if len(result.OutputTail) > e.MaxOutputLines {
				result.OutputTail = result.OutputTail[len(result.OutputTail)-e.MaxOutputLines:]
			}
			e.Reporter.StepOutput(step, line)
		},
		warn: func(message string) {
			result.Warnings = append(result.Warnings, message)
			e.Reporter.StepWarning(step, message)
		},
	}

	e.Reporter.StepStart(step)

	err := step.Run(planContext)
	if err != nil {
		result.Error = err.Error()
		if step.Optional {
			result.Warnings = append(result.Warnings, err.Error())
			result.finish(StatusWarning)
			return result, err
		}

		result.finish(StatusFailed)
		return result, err
	}

	if result.HasWarnings() {
		result.finish(StatusWarning)
		return result, nil
	}

	result.finish(StatusSuccess)
	return result, nil
}

func (e Executor) runRollbacks(ctx context.Context, planResult *PlanResult, completed []StepSpec, failedStep StepSpec, stepResult StepResult) error {
	var errs []error

	e.Reporter.RollbackStart(stepResult)

	if failedStep.Rollback != nil {
		err := e.runRollbackStep(ctx, planResult, failedStep)
		if err != nil {
			errs = append(errs, err)
		}
	}

	for _, step := range slices.Backward(completed) {
		if step.Rollback == nil {
			continue
		}
		err := e.runRollbackStep(ctx, planResult, step)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (e Executor) runRollbackStep(ctx context.Context, planResult *PlanResult, step StepSpec) error {
	result := newRollbackResult(step)
	e.Reporter.RollbackStepStart(step)

	stepCtx := ctx
	if step.Timeout > 0 {
		var cancel context.CancelFunc
		stepCtx, cancel = context.WithTimeout(ctx, step.Timeout)
		defer cancel()
	}

	planContext := Context{
		Context: stepCtx,
		output: func(line string) {
			e.Reporter.StepOutput(step, line)
		},
		warn: func(message string) {
			e.Reporter.StepWarning(step, message)
		},
	}

	err := step.Rollback(planContext)
	if err != nil {
		result.Error = err.Error()
		result.finish(StatusFailed)
		planResult.Rollbacks = append(planResult.Rollbacks, result)
		e.Reporter.RollbackStepFailure(result)
		return fmt.Errorf("rollback %q: %w", step.Name, err)
	}

	result.finish(StatusSuccess)
	planResult.Rollbacks = append(planResult.Rollbacks, result)
	e.Reporter.RollbackStepSuccess(result)

	return nil
}
