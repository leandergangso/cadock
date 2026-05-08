package plan

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Executor runs a plan.
type Executor struct {
	Reporter       Reporter
	MaxOutputLines int
}

// NewExecutor creates an executor.
func NewExecutor(reporter Reporter) Executor {
	if reporter == nil {
		reporter = NoopReporter{}
	}

	return Executor{
		Reporter:       reporter,
		MaxOutputLines: 80,
	}
}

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

	return fmt.Sprintf("plan %q failed: %v", e.Result.Name, e.Cause)
}

// Unwrap returns the underlying cause.
func (e *ExecutionError) Unwrap() error {
	return e.Cause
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
		e.Reporter.PlanFailure(ctx, result)
		return result, &ExecutionError{Result: result, Cause: err}
	}

	e.Reporter.PlanStart(ctx, p)

	completed := []StepDef{}

	for _, step := range p.Steps {
		err = ctx.Err()
		if err != nil {
			failed := newStepResult(step)
			failed.Error = err.Error()
			failed.finish(StatusCanceled)
			result.Steps = append(result.Steps, failed)

			undoErr := e.undo(ctx, &result, completed, step, failed)
			result.Status = StatusCanceled
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			e.Reporter.PlanFailure(ctx, result)

			return result, &ExecutionError{Result: result, Cause: errors.Join(err, undoErr)}
		}

		shouldRun, reason, err := e.shouldRun(ctx, step)
		if err != nil {
			failed := newStepResult(step)
			failed.Error = err.Error()
			failed.finish(StatusFailed)
			result.Steps = append(result.Steps, failed)
			e.Reporter.StepFailure(ctx, failed)

			undoErr := e.undo(ctx, &result, completed, step, failed)
			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			e.Reporter.PlanFailure(ctx, result)

			return result, &ExecutionError{Result: result, Cause: errors.Join(err, undoErr)}
		}

		if !shouldRun {
			skipped := newStepResult(step)
			skipped.SkipReason = reason
			skipped.finish(StatusSkipped)
			result.Steps = append(result.Steps, skipped)
			e.Reporter.StepSkipped(ctx, step, reason)
			continue
		}

		stepResult, err := e.runStep(ctx, step)
		result.Steps = append(result.Steps, stepResult)

		if err != nil {
			if step.Optional {
				e.Reporter.StepWarning(ctx, step, err.Error())
				e.Reporter.StepSuccess(ctx, stepResult)
				continue
			}

			e.Reporter.StepFailure(ctx, stepResult)

			undoErr := e.undo(ctx, &result, completed, step, stepResult)
			result.Status = StatusFailed
			result.FinishedAt = time.Now()
			result.Duration = result.FinishedAt.Sub(result.StartedAt)
			e.Reporter.PlanFailure(ctx, result)

			return result, &ExecutionError{Result: result, Cause: errors.Join(err, undoErr)}
		}

		completed = append(completed, step)
		e.Reporter.StepSuccess(ctx, stepResult)
	}

	result.Status = StatusSuccess
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)
	e.Reporter.PlanSuccess(ctx, result)

	return result, nil
}

func (e Executor) shouldRun(ctx context.Context, step StepDef) (bool, string, error) {
	if step.Condition == nil {
		return true, "", nil
	}

	return step.Condition(ctx)
}

func (e Executor) runStep(ctx context.Context, step StepDef) (StepResult, error) {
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

			e.Reporter.StepOutput(stepCtx, step, line)
		},
		warn: func(message string) {
			result.Warnings = append(result.Warnings, message)
			e.Reporter.StepWarning(stepCtx, step, message)
		},
	}

	e.Reporter.StepStart(stepCtx, step)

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

func (e Executor) undo(ctx context.Context, result *PlanResult, completed []StepDef, failedStep StepDef, failed StepResult) error {
	e.Reporter.UndoStart(ctx, failed)

	var errs []error

	if failedStep.Undo != nil {
		err := e.undoStep(ctx, result, failedStep)
		if err != nil {
			errs = append(errs, err)
		}
	}

	for index := len(completed) - 1; index >= 0; index-- {
		step := completed[index]
		if step.Undo == nil {
			continue
		}

		err := e.undoStep(ctx, result, step)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (e Executor) undoStep(ctx context.Context, result *PlanResult, step StepDef) error {
	undoResult := newUndoResult(step)
	e.Reporter.UndoStepStart(ctx, step)

	planContext := Context{
		Context: ctx,
		output: func(line string) {
			e.Reporter.StepOutput(ctx, step, line)
		},
		warn: func(message string) {
			e.Reporter.StepWarning(ctx, step, message)
		},
	}

	err := step.Undo(planContext)
	if err != nil {
		undoResult.Error = err.Error()
		undoResult.finish(StatusFailed)
		result.Undos = append(result.Undos, undoResult)
		e.Reporter.UndoStepFailure(ctx, undoResult)
		return fmt.Errorf("undo %q: %w", step.Name, err)
	}

	undoResult.finish(StatusSuccess)
	result.Undos = append(result.Undos, undoResult)
	e.Reporter.UndoStepSuccess(ctx, undoResult)

	return nil
}
