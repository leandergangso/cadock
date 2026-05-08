package plan

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Executor executes plans sequentially.
type Executor struct {
	reporter        Reporter
	rollbackOnError bool
	cleanupOnError  bool
	maxOutputLines  int
}

// ExecutorOption customizes an executor.
type ExecutorOption func(*Executor)

// NewExecutor creates an executor with safe defaults.
func NewExecutor(opts ...ExecutorOption) *Executor {
	e := &Executor{
		reporter:        NoopReporter{},
		rollbackOnError: true,
		cleanupOnError:  true,
		maxOutputLines:  50,
	}

	for _, opt := range opts {
		opt(e)
	}

	if e.reporter == nil {
		e.reporter = NoopReporter{}
	}

	return e
}

// WithReporter sets the reporter used for plan events.
func WithReporter(reporter Reporter) ExecutorOption {
	return func(e *Executor) {
		e.reporter = reporter
	}
}

// WithRollbackOnError controls whether rollback hooks run on failure.
func WithRollbackOnError(enabled bool) ExecutorOption {
	return func(e *Executor) {
		e.rollbackOnError = enabled
	}
}

// WithCleanupOnError controls whether cleanup hooks run on failure.
func WithCleanupOnError(enabled bool) ExecutorOption {
	return func(e *Executor) {
		e.cleanupOnError = enabled
	}
}

// WithMaxOutputLines controls how many output lines are kept for failure summaries.
func WithMaxOutputLines(lines int) ExecutorOption {
	return func(e *Executor) {
		e.maxOutputLines = lines
	}
}

// ExecutionError wraps a failed plan result and the root cause.
type ExecutionError struct {
	Result PlanResult
	Cause  error
}

// Error returns a human-readable error.
func (e *ExecutionError) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("plan %q failed", e.Result.Name)
	}

	return fmt.Sprintf("plan %q failed: %v", e.Result.Name, e.Cause)
}

// Unwrap returns the root cause.
func (e *ExecutionError) Unwrap() error {
	return e.Cause
}

// Execute runs the plan sequentially.
func (e *Executor) Execute(ctx context.Context, p Plan) (PlanResult, error) {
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

		e.reporter.PlanFailure(ctx, result)

		return result, &ExecutionError{
			Result: result,
			Cause:  err,
		}
	}

	exec := newExecution(p.Name, e.reporter, e.maxOutputLines)
	e.reporter.PlanStart(ctx, p)

	var completed []Step

	for _, step := range p.Steps {
		err = ctx.Err()
		if err != nil {
			failed := StepResult{
				ID:        step.ID(),
				Name:      step.Name(),
				Status:    StatusCanceled,
				StartedAt: time.Now(),
				Error:     err.Error(),
			}
			failed.finish(StatusCanceled)

			result.Steps = append(result.Steps, failed)

			cause := e.handleFailure(ctx, exec, &result, completed, step, failed)

			result.Status = StatusCanceled
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)

			e.reporter.PlanFailure(ctx, result)

			return result, &ExecutionError{
				Result: result,
				Cause:  errors.Join(err, cause),
			}
		}

		shouldRun, reason, err := shouldRun(ctx, step, exec)
		if err != nil {
			failed := newStepResult(step)
			failed.Error = err.Error()
			failed.finish(StatusFailed)

			result.Steps = append(result.Steps, failed)
			e.reporter.StepFailure(ctx, failed)

			cause := e.handleFailure(ctx, exec, &result, completed, step, failed)

			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)

			e.reporter.PlanFailure(ctx, result)

			return result, &ExecutionError{
				Result: result,
				Cause:  errors.Join(err, cause),
			}
		}

		if !shouldRun {
			skipped := StepResult{
				ID:         step.ID(),
				Name:       step.Name(),
				Status:     StatusSkipped,
				StartedAt:  time.Now(),
				SkipReason: reason,
			}
			skipped.finish(StatusSkipped)

			result.Steps = append(result.Steps, skipped)
			e.reporter.StepSkipped(ctx, step, reason)

			continue
		}

		stepResult := newStepResult(step)

		exec.setCurrent(step, &stepResult)
		e.reporter.StepStart(ctx, step)

		err = step.Run(ctx, exec)

		exec.clearCurrent()

		if err != nil {
			if isOptional(step) {
				stepResult.Error = err.Error()
				stepResult.Warnings = append(stepResult.Warnings, err.Error())
				stepResult.finish(StatusWarning)

				result.Steps = append(result.Steps, stepResult)
				e.reporter.StepWarning(ctx, step, err.Error())
				e.reporter.StepSuccess(ctx, stepResult)

				continue
			}

			stepResult.Error = err.Error()
			stepResult.finish(StatusFailed)

			result.Steps = append(result.Steps, stepResult)
			e.reporter.StepFailure(ctx, stepResult)

			cause := e.handleFailure(ctx, exec, &result, completed, step, stepResult)

			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)

			e.reporter.PlanFailure(ctx, result)

			return result, &ExecutionError{
				Result: result,
				Cause:  errors.Join(err, cause),
			}
		}

		if stepResult.HasWarnings() {
			stepResult.finish(StatusWarning)
		} else {
			stepResult.finish(StatusSuccess)
		}

		result.Steps = append(result.Steps, stepResult)
		completed = append(completed, step)

		e.reporter.StepSuccess(ctx, stepResult)
	}

	result.Status = StatusSuccess
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)

	e.reporter.PlanSuccess(ctx, result)

	return result, nil
}

func (e *Executor) handleFailure(ctx context.Context, exec *Execution, result *PlanResult, completed []Step, failedStep Step, failedResult StepResult) error {
	var errs []error

	if e.rollbackOnError {
		err := e.rollback(ctx, exec, result, completed, failedResult)
		if err != nil {
			errs = append(errs, err)
		}
	}

	if e.cleanupOnError {
		err := e.cleanup(ctx, exec, result, completed, failedStep, failedResult)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (e *Executor) rollback(ctx context.Context, exec *Execution, result *PlanResult, completed []Step, failed StepResult) error {
	e.reporter.RollbackStart(ctx, failed)

	var errs []error

	for index := len(completed) - 1; index >= 0; index-- {
		step := completed[index]
		rollback, ok := step.(RollbackStep)
		if !ok {
			continue
		}

		action := newActionResult(ActionRollback, step)
		e.reporter.RollbackStepStart(ctx, step)

		err := rollback.Rollback(ctx, exec)
		if err != nil {
			action.Error = err.Error()
			action.finish(StatusFailed)

			result.Rollbacks = append(result.Rollbacks, action)
			e.reporter.RollbackStepFailure(ctx, action)

			errs = append(errs, fmt.Errorf("rollback %q: %w", step.Name(), err))
			continue
		}

		action.finish(StatusSuccess)
		result.Rollbacks = append(result.Rollbacks, action)
		e.reporter.RollbackStepSuccess(ctx, action)
	}

	return errors.Join(errs...)
}

func (e *Executor) cleanup(ctx context.Context, exec *Execution, result *PlanResult, completed []Step, failedStep Step, failed StepResult) error {
	e.reporter.CleanupStart(ctx, failed)

	var errs []error

	if failedStep != nil {
		err := e.cleanupStep(ctx, exec, result, failedStep)
		if err != nil {
			errs = append(errs, err)
		}
	}

	for index := len(completed) - 1; index >= 0; index-- {
		step := completed[index]
		err := e.cleanupStep(ctx, exec, result, step)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (e *Executor) cleanupStep(ctx context.Context, exec *Execution, result *PlanResult, step Step) error {
	cleanup, ok := step.(CleanupStep)
	if !ok {
		return nil
	}

	action := newActionResult(ActionCleanup, step)
	e.reporter.CleanupStepStart(ctx, step)

	err := cleanup.Cleanup(ctx, exec)
	if err != nil {
		action.Error = err.Error()
		action.finish(StatusFailed)

		result.Cleanups = append(result.Cleanups, action)
		e.reporter.CleanupStepFailure(ctx, action)

		return fmt.Errorf("cleanup %q: %w", step.Name(), err)
	}

	action.finish(StatusSuccess)
	result.Cleanups = append(result.Cleanups, action)
	e.reporter.CleanupStepSuccess(ctx, action)

	return nil
}

func shouldRun(ctx context.Context, step Step, exec *Execution) (bool, string, error) {
	conditional, ok := step.(ConditionalStep)
	if !ok {
		return true, "", nil
	}

	return conditional.ShouldRun(ctx, exec)
}

func isOptional(step Step) bool {
	optional, ok := step.(OptionalStep)
	return ok && optional.Optional()
}
