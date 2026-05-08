package plan

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

type Execution struct {
	planName       string
	reporter       Reporter
	maxOutputLines int

	mu            sync.Mutex
	values        map[string]any
	currentStep   Step
	currentResult *StepResult
}

func newExecution(planName string, reporter Reporter, maxOutputLines int) *Execution {
	if maxOutputLines <= 0 {
		maxOutputLines = 50
	}

	return &Execution{
		planName:       planName,
		reporter:       reporter,
		maxOutputLines: maxOutputLines,
		values:         map[string]any{},
	}
}

func (e *Execution) PlanName() string {
	return e.planName
}

func (e *Execution) Set(key string, value any) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.values[key] = value
}

func (e *Execution) Get(key string) (any, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	value, ok := e.values[key]
	return value, ok
}

func (e *Execution) String(key string) (string, bool) {
	value, ok := e.Get(key)
	if !ok {
		return "", false
	}

	s, ok := value.(string)
	return s, ok
}

func Value[T any](exec *Execution, key string) (T, bool) {
	var zero T

	value, ok := exec.Get(key)
	if !ok {
		return zero, false
	}

	typed, ok := value.(T)
	if !ok {
		return zero, false
	}

	return typed, true
}

func (e *Execution) Output(ctx context.Context, line string) {
	lines := splitLines(line)
	for _, item := range lines {
		e.outputLine(ctx, item)
	}
}

func (e *Execution) Outputf(ctx context.Context, format string, args ...any) {
	e.Output(ctx, fmt.Sprintf(format, args...))
}

func (e *Execution) Warn(ctx context.Context, message string) {
	e.mu.Lock()
	step := e.currentStep

	if e.currentResult != nil {
		e.currentResult.Warnings = append(e.currentResult.Warnings, message)
	}

	e.mu.Unlock()

	if step != nil {
		e.reporter.StepWarning(ctx, step, message)
	}
}

func (e *Execution) Warnf(ctx context.Context, format string, args ...any) {
	e.Warn(ctx, fmt.Sprintf(format, args...))
}

func (e *Execution) setCurrent(step Step, result *StepResult) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.currentStep = step
	e.currentResult = result
}

func (e *Execution) clearCurrent() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.currentStep = nil
	e.currentResult = nil
}

func (e *Execution) outputLine(ctx context.Context, line string) {
	e.mu.Lock()

	step := e.currentStep
	result := e.currentResult

	if result != nil {
		result.OutputTail = append(result.OutputTail, line)

		if len(result.OutputTail) > e.maxOutputLines {
			result.OutputTail = result.OutputTail[len(result.OutputTail)-e.maxOutputLines:]
		}
	}

	e.mu.Unlock()

	if step != nil {
		e.reporter.StepOutput(ctx, step, line)
	}
}

func splitLines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}

	return strings.Split(s, "\n")
}
