package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/leandergangso/cadock/internal/plan"
)

// PlanReporter renders plan execution events to the terminal.
type PlanReporter struct {
	out     io.Writer
	errOut  io.Writer
	verbose bool
	noColor bool

	mu         sync.Mutex
	warnings   []string
	errors     []string
	activeStep string

	styles planStyles
}

// PlanReporterOption customizes a PlanReporter.
type PlanReporterOption func(*PlanReporter)

// NewPlanReporter creates a terminal reporter for plan execution.
func NewPlanReporter(opts ...PlanReporterOption) *PlanReporter {
	r := &PlanReporter{
		out:    os.Stdout,
		errOut: os.Stderr,
	}

	for _, opt := range opts {
		opt(r)
	}

	r.styles = newPlanStyles(r.noColor)

	return r
}

// WithOutput sets the standard output writer.
func WithOutput(out io.Writer) PlanReporterOption {
	return func(r *PlanReporter) {
		if out != nil {
			r.out = out
		}
	}
}

// WithErrorOutput sets the error output writer.
func WithErrorOutput(out io.Writer) PlanReporterOption {
	return func(r *PlanReporter) {
		if out != nil {
			r.errOut = out
		}
	}
}

// WithVerbose enables per-step output streaming.
func WithVerbose(enabled bool) PlanReporterOption {
	return func(r *PlanReporter) {
		r.verbose = enabled
	}
}

// WithNoColor disables colored output.
func WithNoColor(enabled bool) PlanReporterOption {
	return func(r *PlanReporter) {
		r.noColor = enabled
	}
}

// PlanStart renders the plan header.
func (r *PlanReporter) PlanStart(_ context.Context, p plan.Plan) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintln(r.out, r.styles.Title.Render(p.Name))
	fmt.Fprintln(r.out)
}

// StepStart renders a started step.
func (r *PlanReporter) StepStart(_ context.Context, step plan.Step) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.activeStep = step.ID()
	fmt.Fprintf(r.out, "%s %s\n", r.styles.Pending.Render("→"), step.Name())
}

// StepOutput renders output when verbose mode is enabled.
func (r *PlanReporter) StepOutput(_ context.Context, step plan.Step, line string) {
	if !r.verbose {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	prefix := r.styles.Muted.Render("│")
	if step.ID() != r.activeStep {
		prefix = r.styles.Muted.Render("·")
	}

	fmt.Fprintf(r.out, "%s %s\n", prefix, r.styles.Output.Render(line))
}

// StepWarning renders and stores a warning.
func (r *PlanReporter) StepWarning(_ context.Context, step plan.Step, warning string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	message := fmt.Sprintf("%s: %s", step.Name(), warning)
	r.warnings = append(r.warnings, message)

	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Warning.Render("!"), r.styles.WarningText.Render(message))
}

// StepSkipped renders a skipped step.
func (r *PlanReporter) StepSkipped(_ context.Context, step plan.Step, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if reason == "" {
		reason = "skipped"
	}

	fmt.Fprintf(r.out, "%s %s %s\n", r.styles.Skipped.Render("−"), step.Name(), r.styles.Muted.Render("("+reason+")"))
}

// StepSuccess renders a successful step.
func (r *PlanReporter) StepSuccess(_ context.Context, result plan.StepResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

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

	message := result.Error
	if message == "" {
		message = "step failed"
	}

	r.errors = append(r.errors, fmt.Sprintf("%s: %s", result.Name, message))

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Failure.Render("✗"), result.Name, r.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Failure.Render("error:"), message)

	if len(result.OutputTail) > 0 {
		r.printOutputTail(result.OutputTail)
	}
}

// RollbackStart renders the rollback section header.
func (r *PlanReporter) RollbackStart(_ context.Context, failed plan.StepResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintln(r.errOut)
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Warning.Render("rollback"), r.styles.Muted.Render("after failed step: "+failed.Name))
}

// RollbackStepStart renders a started rollback action.
func (r *PlanReporter) RollbackStepStart(_ context.Context, step plan.Step) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Pending.Render("→"), step.Name())
}

// RollbackStepSuccess renders a successful rollback action.
func (r *PlanReporter) RollbackStepSuccess(_ context.Context, result plan.ActionResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Success.Render("✓"), result.StepName, r.styles.Muted.Render(formatDuration(result.Duration)))
}

// RollbackStepFailure renders a failed rollback action.
func (r *PlanReporter) RollbackStepFailure(_ context.Context, result plan.ActionResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	message := result.Error
	if message == "" {
		message = "rollback failed"
	}

	r.errors = append(r.errors, fmt.Sprintf("rollback %s: %s", result.StepName, message))

	fmt.Fprintf(r.errOut, "%s rollback %s %s\n", r.styles.Failure.Render("✗"), result.StepName, r.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Failure.Render("error:"), message)
}

// CleanupStart renders the cleanup section header.
func (r *PlanReporter) CleanupStart(_ context.Context, failed plan.StepResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintln(r.errOut)
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Warning.Render("cleanup"), r.styles.Muted.Render("after failed step: "+failed.Name))
}

// CleanupStepStart renders a started cleanup action.
func (r *PlanReporter) CleanupStepStart(_ context.Context, step plan.Step) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Pending.Render("→"), step.Name())
}

// CleanupStepSuccess renders a successful cleanup action.
func (r *PlanReporter) CleanupStepSuccess(_ context.Context, result plan.ActionResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Success.Render("✓"), result.StepName, r.styles.Muted.Render(formatDuration(result.Duration)))
}

// CleanupStepFailure renders a failed cleanup action.
func (r *PlanReporter) CleanupStepFailure(_ context.Context, result plan.ActionResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	message := result.Error
	if message == "" {
		message = "cleanup failed"
	}

	r.errors = append(r.errors, fmt.Sprintf("cleanup %s: %s", result.StepName, message))

	fmt.Fprintf(r.errOut, "%s cleanup %s %s\n", r.styles.Failure.Render("✗"), result.StepName, r.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Failure.Render("error:"), message)
}

// PlanSuccess renders the successful plan summary.
func (r *PlanReporter) PlanSuccess(_ context.Context, result plan.PlanResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintln(r.out)

	if len(r.warnings) > 0 {
		r.printWarnings()
	}

	fmt.Fprintf(r.out, "%s %s %s\n", r.styles.Success.Render("✓"), r.styles.SuccessText.Render(result.Name+" complete"), r.styles.Muted.Render(formatDuration(result.Duration)))
}

// PlanFailure renders the failed plan summary.
func (r *PlanReporter) PlanFailure(_ context.Context, result plan.PlanResult) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintln(r.errOut)

	if len(r.warnings) > 0 {
		r.printWarnings()
	}

	if len(r.errors) > 0 {
		r.printErrors()
	}

	fmt.Fprintf(r.errOut, "%s %s %s\n", r.styles.Failure.Render("✗"), r.styles.FailureText.Render(result.Name+" failed"), r.styles.Muted.Render(formatDuration(result.Duration)))
}

func (r *PlanReporter) printOutputTail(lines []string) {
	fmt.Fprintln(r.errOut)
	fmt.Fprintln(r.errOut, r.styles.Muted.Render("last output:"))

	for _, line := range lines {
		fmt.Fprintf(r.errOut, "%s %s\n", r.styles.Muted.Render("│"), r.styles.Output.Render(line))
	}
}

func (r *PlanReporter) printWarnings() {
	fmt.Fprintln(r.errOut, r.styles.Warning.Render("warnings:"))

	for _, warning := range r.warnings {
		fmt.Fprintf(r.errOut, "  %s %s\n", r.styles.Warning.Render("!"), warning)
	}

	fmt.Fprintln(r.errOut)
}

func (r *PlanReporter) printErrors() {
	fmt.Fprintln(r.errOut, r.styles.Failure.Render("errors:"))

	for _, item := range r.errors {
		fmt.Fprintf(r.errOut, "  %s %s\n", r.styles.Failure.Render("✗"), item)
	}

	fmt.Fprintln(r.errOut)
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return ""
	}

	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}

	return d.Round(100 * time.Millisecond).String()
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
