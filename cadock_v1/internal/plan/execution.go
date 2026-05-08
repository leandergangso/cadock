package plan

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Execution is the mutable context shared by steps while a plan runs.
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

// PlanName returns the plan name.
func (e *Execution) PlanName() string {
	return e.planName
}

// Set stores a value that later steps can read.
func (e *Execution) Set(key string, value any) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.values[key] = value
}

// Get reads a value stored by another step.
func (e *Execution) Get(key string) (any, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	value, ok := e.values[key]
	return value, ok
}

// String reads a string value stored by another step.
func (e *Execution) String(key string) (string, bool) {
	value, ok := e.Get(key)
	if !ok {
		return "", false
	}

	str, ok := value.(string)
	return str, ok
}

// Value reads and type-asserts a value stored in the execution context.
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

// Output records step output and forwards it to the reporter.
func (e *Execution) Output(ctx context.Context, text string) {
	for _, line := range splitLines(text) {
		e.outputLine(ctx, line)
	}
}

// Outputf formats step output and records it.
func (e *Execution) Outputf(ctx context.Context, format string, args ...any) {
	e.Output(ctx, fmt.Sprintf(format, args...))
}

// Warn records a warning and forwards it to the reporter.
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

// Warnf formats and records a warning.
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
