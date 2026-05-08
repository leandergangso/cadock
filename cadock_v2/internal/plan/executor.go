package plan

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Executor runs plans sequentially.
type Executor struct {
	Reporter        Reporter
	RollbackOnError bool
	CleanupOnError  bool
	MaxOutputLines  int
}

// Option configures an Executor.
type Option func(*Executor)

// NewExecutor creates a plan executor with safe defaults.
func NewExecutor(opts ...Option) *Executor {
	executor := &Executor{
		Reporter:        NoopReporter{},
		RollbackOnError: true,
		CleanupOnError:  true,
		MaxOutputLines:  50,
	}

	for _, opt := range opts {
		opt(executor)
	}

	if executor.Reporter == nil {
		executor.Reporter = NoopReporter{}
	}

	return executor
}

// WithReporter sets the reporter used by the executor.
func WithReporter(reporter Reporter) Option {
	return func(executor *Executor) {
		executor.Reporter = reporter
	}
}

// WithMaxOutputLines sets how many output lines are kept for failure summaries.
func WithMaxOutputLines(lines int) Option {
	return func(executor *Executor) {
		executor.MaxOutputLines = lines
	}
}

// ExecutionError wraps the failed plan result.
type ExecutionError struct {
	Result PlanResult
	Cause  error
}

func (err *ExecutionError) Error() string {
	if err.Cause == nil {
		return fmt.Sprintf("plan %q failed", err.Result.Name)
	}

	return fmt.Sprintf("plan %q failed: %v", err.Result.Name, err.Cause)
}

func (err *ExecutionError) Unwrap() error {
	return err.Cause
}

// Execute runs the plan and performs rollback/cleanup on failure.
func (executor *Executor) Execute(ctx context.Context, plan Plan) (PlanResult, error) {
	result := PlanResult{
		Name:      plan.Name,
		Status:    StatusRunning,
		StartedAt: time.Now(),
	}

	err := plan.Validate()
	if err != nil {
		result.Status = StatusFailed
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
		executor.Reporter.PlanFailure(ctx, result)
		return result, &ExecutionError{Result: result, Cause: err}
	}

	exec := newExecution(executor.Reporter, executor.MaxOutputLines)
	executor.Reporter.PlanStart(ctx, plan)

	completed := []Step{}

	for _, step := range plan.Steps {
		ctxErr := ctx.Err()
		if ctxErr != nil {
			failed := newStepResult(step)
			failed.Error = ctxErr.Error()
			failed.finish(StatusCanceled)
			result.Steps = append(result.Steps, failed)
			cause := executor.handleFailure(ctx, exec, &result, completed, step, failed)
			result.Status = StatusCanceled
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			executor.Reporter.PlanFailure(ctx, result)
			return result, &ExecutionError{Result: result, Cause: errors.Join(ctxErr, cause)}
		}

		shouldRun, reason, err := stepShouldRun(ctx, step)
		if err != nil {
			failed := newStepResult(step)
			failed.Error = err.Error()
			failed.finish(StatusFailed)
			result.Steps = append(result.Steps, failed)
			executor.Reporter.StepFailure(ctx, failed)
			cause := executor.handleFailure(ctx, exec, &result, completed, step, failed)
			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			executor.Reporter.PlanFailure(ctx, result)
			return result, &ExecutionError{Result: result, Cause: errors.Join(err, cause)}
		}

		if !shouldRun {
			skipped := newStepResult(step)
			skipped.SkipReason = reason
			skipped.finish(StatusSkipped)
			result.Steps = append(result.Steps, skipped)
			executor.Reporter.StepSkipped(ctx, step, reason)
			continue
		}

		stepResult := newStepResult(step)
		exec.setStep(step, &stepResult)
		executor.Reporter.StepStart(ctx, step)

		err = step.Run(ctx, exec)
		exec.clearStep()

		if err != nil {
			if step.Optional {
				stepResult.Error = err.Error()
				stepResult.Warnings = append(stepResult.Warnings, err.Error())
				stepResult.finish(StatusWarning)
				result.Steps = append(result.Steps, stepResult)
				executor.Reporter.StepWarning(ctx, step, err.Error())
				executor.Reporter.StepSuccess(ctx, stepResult)
				continue
			}

			stepResult.Error = err.Error()
			stepResult.finish(StatusFailed)
			result.Steps = append(result.Steps, stepResult)
			executor.Reporter.StepFailure(ctx, stepResult)
			cause := executor.handleFailure(ctx, exec, &result, completed, step, stepResult)
			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			executor.Reporter.PlanFailure(ctx, result)
			return result, &ExecutionError{Result: result, Cause: errors.Join(err, cause)}
		}

		if stepResult.HasWarnings() {
			stepResult.finish(StatusWarning)
		} else {
			stepResult.finish(StatusSuccess)
		}

		result.Steps = append(result.Steps, stepResult)
		completed = append(completed, step)
		executor.Reporter.StepSuccess(ctx, stepResult)
	}

	result.Status = StatusSuccess
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)
	executor.Reporter.PlanSuccess(ctx, result)

	return result, nil
}

func stepShouldRun(ctx context.Context, step Step) (bool, string, error) {
	if step.Condition == nil {
		return true, "", nil
	}

	return step.Condition(ctx)
}

func (executor *Executor) handleFailure(ctx context.Context, exec *Execution, result *PlanResult, completed []Step, failedStep Step, failedResult StepResult) error {
	var errs []error

	if executor.RollbackOnError {
		err := executor.rollback(ctx, exec, result, completed, failedResult)
		if err != nil {
			errs = append(errs, err)
		}
	}

	if executor.CleanupOnError {
		err := executor.cleanup(ctx, exec, result, completed, failedStep, failedResult)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (executor *Executor) rollback(ctx context.Context, exec *Execution, result *PlanResult, completed []Step, failed StepResult) error {
	executor.Reporter.RollbackStart(ctx, failed)
	var errs []error

	for index := len(completed) - 1; index >= 0; index-- {
		step := completed[index]
		if step.Rollback == nil {
			continue
		}

		action := newActionResult(ActionRollback, step)
		executor.Reporter.RollbackStepStart(ctx, step)

		err := step.Rollback(ctx, exec)
		if err != nil {
			action.Error = err.Error()
			action.finish(StatusFailed)
			result.Rollbacks = append(result.Rollbacks, action)
			executor.Reporter.RollbackStepFailure(ctx, action)
			errs = append(errs, fmt.Errorf("rollback %q: %w", step.Name, err))
			continue
		}

		action.finish(StatusSuccess)
		result.Rollbacks = append(result.Rollbacks, action)
		executor.Reporter.RollbackStepSuccess(ctx, action)
	}

	return errors.Join(errs...)
}

func (executor *Executor) cleanup(ctx context.Context, exec *Execution, result *PlanResult, completed []Step, failedStep Step, failed StepResult) error {
	executor.Reporter.CleanupStart(ctx, failed)
	var errs []error

	err := executor.cleanupStep(ctx, exec, result, failedStep)
	if err != nil {
		errs = append(errs, err)
	}

	for index := len(completed) - 1; index >= 0; index-- {
		step := completed[index]
		err = executor.cleanupStep(ctx, exec, result, step)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (executor *Executor) cleanupStep(ctx context.Context, exec *Execution, result *PlanResult, step Step) error {
	if step.Cleanup == nil {
		return nil
	}

	action := newActionResult(ActionCleanup, step)
	executor.Reporter.CleanupStepStart(ctx, step)

	err := step.Cleanup(ctx, exec)
	if err != nil {
		action.Error = err.Error()
		action.finish(StatusFailed)
		result.Cleanups = append(result.Cleanups, action)
		executor.Reporter.CleanupStepFailure(ctx, action)
		return fmt.Errorf("cleanup %q: %w", step.Name, err)
	}

	action.finish(StatusSuccess)
	result.Cleanups = append(result.Cleanups, action)
	executor.Reporter.CleanupStepSuccess(ctx, action)

	return nil
}
