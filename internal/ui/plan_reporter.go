package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/leandergangso/cadock/internal/plan"
)

// PlanReporter renders plan execution to the terminal.
type PlanReporter struct {
	out     io.Writer
	errOut  io.Writer
	verbose bool
	noColor bool

	mu       sync.Mutex
	warnings []string
	errors   []string
	spinner  *spinnerState
	styles   planStyles
}

// PlanReporterOption configures a PlanReporter.
type PlanReporterOption func(*PlanReporter)

// NewPlanReporter creates a terminal plan reporter.
func NewPlanReporter(opts ...PlanReporterOption) *PlanReporter {
	reporter := &PlanReporter{
		out:    os.Stdout,
		errOut: os.Stderr,
	}

	for _, opt := range opts {
		opt(reporter)
	}

	reporter.styles = newPlanStyles(reporter.noColor)

	return reporter
}

// WithOutput sets stdout for user-facing output.
func WithOutput(out io.Writer) PlanReporterOption {
	return func(reporter *PlanReporter) {
		if out != nil {
			reporter.out = out
		}
	}
}

// WithErrorOutput sets stderr for warnings and errors.
func WithErrorOutput(out io.Writer) PlanReporterOption {
	return func(reporter *PlanReporter) {
		if out != nil {
			reporter.errOut = out
		}
	}
}

// WithVerbose enables live command output.
func WithVerbose(enabled bool) PlanReporterOption {
	return func(reporter *PlanReporter) {
		reporter.verbose = enabled
	}
}

// WithNoColor disables colored output.
func WithNoColor(enabled bool) PlanReporterOption {
	return func(reporter *PlanReporter) {
		reporter.noColor = enabled
	}
}

// PlanStart renders the plan header.
func (r *PlanReporter) PlanStart(_ context.Context, p plan.Plan) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintln(r.out, r.styles.Title.Render(p.Name))
	fmt.Fprintln(r.out)
}

// StepStart renders a pending step.
func (r *PlanReporter) StepStart(_ context.Context, step plan.StepDef) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.verbose {
		fmt.Fprintf(r.out, "%s %s\n", r.styles.Pending.Render("→"), step.Name)
		return
	}

	r.startSpinnerLocked(step.Name)
}

// StepOutput renders or stores command output for a step.
func (r *PlanReporter) StepOutput(_ context.Context, _ plan.StepDef, line string) {
	if !r.verbose {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.out, "%s %s\n", r.styles.Muted.Render("│"), r.styles.Output.Render(line))
}

// StepWarning renders a warning and persists it for the summary.
func (r *PlanReporter) StepWarning(_ context.Context, step plan.StepDef, warning string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	message := step.Name + ": " + warning
	r.warnings = append(r.warnings, message)

	r.stopSpinnerLocked()
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Warning.Render("!"), r.styles.WarningText.Render(message))
}

// StepSkipped renders a skipped step.
func (r *PlanReporter) StepSkipped(_ context.Context, step plan.StepDef, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if reason == "" {
		reason = "skipped"
	}

	r.stopSpinnerLocked()
	fmt.Fprintf(r.out, "%s %s %s\n", r.styles.Skipped.Render("−"), step.Name, r.styles.Muted.Render("("+reason+")"))
}

// StepSuccess renders a successful step.
func (r *PlanReporter) StepSuccess(_ context.Context, result plan.StepResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopSpinnerLocked()

	icon := r.styles.Success.Render("✓")
	if result.Status == plan.StatusWarning {
		icon = r.styles.Warning.Render("!")
	}

	fmt.Fprintf(r.out, "%s %s %s\n", icon, result.Name, r.styles.Muted.Render(formatDuration(result.Duration)))
}

// StepFailure renders a failed step and its output tail.
func (r *PlanReporter) StepFailure(_ context.Context, result plan.StepResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopSpinnerLocked()

	message := result.Error
	if message == "" {
		message = "step failed"
	}

	r.errors = append(r.errors, result.Name+": "+message)

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Failure.Render("✗"), result.Name, r.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Failure.Render("error:"), message)

	if len(result.OutputTail) > 0 {
		r.printOutputTailLocked(result.OutputTail)
	}
}

// UndoStart renders the beginning of undo work.
func (r *PlanReporter) UndoStart(_ context.Context, failed plan.StepResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopSpinnerLocked()
	fmt.Fprintln(r.errOut)
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Warning.Render("undo"), r.styles.Muted.Render("after failed step: "+failed.Name))
}

// UndoStepStart renders a pending undo step.
func (r *PlanReporter) UndoStepStart(_ context.Context, step plan.StepDef) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Pending.Render("→"), step.Name)
}

// UndoStepSuccess renders a successful undo step.
func (r *PlanReporter) UndoStepSuccess(_ context.Context, result plan.UndoResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Success.Render("✓"), result.StepName, r.styles.Muted.Render(formatDuration(result.Duration)))
}

// UndoStepFailure renders a failed undo step.
func (r *PlanReporter) UndoStepFailure(_ context.Context, result plan.UndoResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	message := result.Error
	if message == "" {
		message = "undo failed"
	}

	r.errors = append(r.errors, "undo "+result.StepName+": "+message)
	fmt.Fprintf(r.errOut, "%s undo %s %s\n", r.styles.Failure.Render("✗"), result.StepName, r.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Failure.Render("error:"), message)
}

// PlanSuccess renders the success summary.
func (r *PlanReporter) PlanSuccess(_ context.Context, result plan.PlanResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopSpinnerLocked()
	fmt.Fprintln(r.out)

	if len(r.warnings) > 0 {
		r.printWarningsLocked()
	}

	fmt.Fprintf(r.out, "%s %s %s\n", r.styles.Success.Render("✓"), r.styles.SuccessText.Render(result.Name+" complete"), r.styles.Muted.Render(formatDuration(result.Duration)))
}

// PlanFailure renders the failure summary.
func (r *PlanReporter) PlanFailure(_ context.Context, result plan.PlanResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopSpinnerLocked()
	fmt.Fprintln(r.errOut)

	if len(r.warnings) > 0 {
		r.printWarningsLocked()
	}

	if len(r.errors) > 0 {
		r.printErrorsLocked()
	}

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Failure.Render("✗"), r.styles.FailureText.Render(result.Name+" failed"), r.styles.Muted.Render(formatDuration(result.Duration)))
}

func (r *PlanReporter) startSpinnerLocked(message string) {
	r.stopSpinnerLocked()

	state := &spinnerState{
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}

	r.spinner = state

	go func() {
		frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		index := 0
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		defer close(state.done)

		for {
			select {
			case <-state.stop:
				fmt.Fprint(r.out, "\r\033[K")
				return
			case <-ticker.C:
				frame := frames[index%len(frames)]
				index++
				fmt.Fprintf(r.out, "\r%s %s", r.styles.Pending.Render(frame), message)
			}
		}
	}()
}

func (r *PlanReporter) stopSpinnerLocked() {
	if r.spinner == nil {
		return
	}

	close(r.spinner.stop)
	<-r.spinner.done
	r.spinner = nil
}

type spinnerState struct {
	stop chan struct{}
	done chan struct{}
}

func (r *PlanReporter) printOutputTailLocked(lines []string) {
	fmt.Fprintln(r.errOut)
	fmt.Fprintln(r.errOut, r.styles.Muted.Render("last output:"))

	for _, line := range lines {
		fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Muted.Render("│"), r.styles.Output.Render(line))
	}
}

func (r *PlanReporter) printWarningsLocked() {
	fmt.Fprintln(r.errOut, r.styles.Warning.Render("warnings:"))

	for _, warning := range r.warnings {
		fmt.Fprintf(r.errOut, "  %s %s\n", r.styles.Warning.Render("!"), warning)
	}

	fmt.Fprintln(r.errOut)
}

func (r *PlanReporter) printErrorsLocked() {
	fmt.Fprintln(r.errOut, r.styles.Failure.Render("errors:"))

	for _, item := range r.errors {
		fmt.Fprintf(r.errOut, "  %s %s\n", r.styles.Failure.Render("✗"), item)
	}

	fmt.Fprintln(r.errOut)
}

func formatDuration(duration time.Duration) string {
	if duration <= 0 {
		return ""
	}

	if duration < time.Second {
		return duration.Round(time.Millisecond).String()
	}

	return duration.Round(100 * time.Millisecond).String()
}

type planStyles struct {
	Title       lipgloss.Style
	Pending     lipgloss.Style
	Success     lipgloss.Style
	SuccessText lipgloss.Style
	Warning     lipgloss.Style
	WarningText lipgloss.Style
	Failure     lipgloss.Style
	FailureText lipgloss.Style
	Skipped     lipgloss.Style
	Muted       lipgloss.Style
	Output      lipgloss.Style
}

func newPlanStyles(noColor bool) planStyles {
	if noColor {
		return planStyles{
			Title:       lipgloss.NewStyle().Bold(true),
			Pending:     lipgloss.NewStyle(),
			Success:     lipgloss.NewStyle(),
			SuccessText: lipgloss.NewStyle().Bold(true),
			Warning:     lipgloss.NewStyle(),
			WarningText: lipgloss.NewStyle(),
			Failure:     lipgloss.NewStyle(),
			FailureText: lipgloss.NewStyle().Bold(true),
			Skipped:     lipgloss.NewStyle(),
			Muted:       lipgloss.NewStyle(),
			Output:      lipgloss.NewStyle(),
		}
	}

	return planStyles{
		Title:       lipgloss.NewStyle().Bold(true),
		Pending:     lipgloss.NewStyle().Foreground(lipgloss.Color("33")),
		Success:     lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
		SuccessText: lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true),
		Warning:     lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		WarningText: lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		Failure:     lipgloss.NewStyle().Foreground(lipgloss.Color("196")),
		FailureText: lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true),
		Skipped:     lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
		Muted:       lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
		Output:      lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
	}
}

// StripEmptyLines removes blank lines from a slice.
func StripEmptyLines(lines []string) []string {
	out := make([]string, 0, len(lines))

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		out = append(out, line)
	}

	return out
}
