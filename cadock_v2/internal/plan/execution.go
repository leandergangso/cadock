package plan

import (
	"context"
	"fmt"
	"strings"
)

// Execution is passed to step functions so they can emit output and warnings.
// It intentionally does not provide a generic value store; shared state should use closures in the engine.
type Execution struct {
	reporter Reporter
	step     Step
	result   *StepResult
	maxLines int
}

func newExecution(reporter Reporter, maxLines int) *Execution {
	if maxLines <= 0 {
		maxLines = 50
	}

	return &Execution{reporter: reporter, maxLines: maxLines}
}

func (exec *Execution) setStep(step Step, result *StepResult) {
	exec.step = step
	exec.result = result
}

func (exec *Execution) clearStep() {
	exec.step = Step{}
	exec.result = nil
}

// Output sends line-oriented step output to the reporter and stores the tail for failures.
func (exec *Execution) Output(ctx context.Context, text string) {
	lines := splitLines(text)
	for _, line := range lines {
		exec.outputLine(ctx, line)
	}
}

// Outputf formats and emits step output.
func (exec *Execution) Outputf(ctx context.Context, format string, args ...any) {
	exec.Output(ctx, fmt.Sprintf(format, args...))
}

// Warn records a warning and sends it to the reporter immediately.
func (exec *Execution) Warn(ctx context.Context, message string) {
	if exec.result != nil {
		exec.result.Warnings = append(exec.result.Warnings, message)
	}

	exec.reporter.StepWarning(ctx, exec.step, message)
}

// Warnf formats and records a warning.
func (exec *Execution) Warnf(ctx context.Context, format string, args ...any) {
	exec.Warn(ctx, fmt.Sprintf(format, args...))
}

func (exec *Execution) outputLine(ctx context.Context, line string) {
	if exec.result != nil {
		exec.result.OutputTail = append(exec.result.OutputTail, line)

		if len(exec.result.OutputTail) > exec.maxLines {
			exec.result.OutputTail = exec.result.OutputTail[len(exec.result.OutputTail)-exec.maxLines:]
		}
	}

	exec.reporter.StepOutput(ctx, exec.step, line)
}

func splitLines(text string) []string {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return nil
	}

	return strings.Split(text, "\n")
}
