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

// PlanReporter renders plan execution to a terminal.
type PlanReporter struct {
	out     io.Writer
	errOut  io.Writer
	verbose bool
	noColor bool

	mu       sync.Mutex
	warnings []string
	errors   []string
	styles   planStyles
}

// PlanReporterOption configures a PlanReporter.
type PlanReporterOption func(*PlanReporter)

// NewPlanReporter creates a terminal reporter for plan execution.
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

// WithOutput sets stdout for the reporter.
func WithOutput(out io.Writer) PlanReporterOption {
	return func(reporter *PlanReporter) {
		if out != nil {
			reporter.out = out
		}
	}
}

// WithErrorOutput sets stderr for the reporter.
func WithErrorOutput(out io.Writer) PlanReporterOption {
	return func(reporter *PlanReporter) {
		if out != nil {
			reporter.errOut = out
		}
	}
}

// WithVerbose enables step output lines.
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

func (reporter *PlanReporter) PlanStart(ctx context.Context, p plan.Plan) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintln(reporter.out, reporter.styles.Title.Render(p.Name))
	fmt.Fprintln(reporter.out)
}

func (reporter *PlanReporter) StepStart(ctx context.Context, step plan.Step) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintf(reporter.out, "%s %s\n", reporter.styles.Pending.Render("→"), step.Name)
}

func (reporter *PlanReporter) StepOutput(ctx context.Context, step plan.Step, line string) {
	if !reporter.verbose {
		return
	}

	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintf(reporter.out, "%s %s\n", reporter.styles.Muted.Render("│"), reporter.styles.Output.Render(line))
}

func (reporter *PlanReporter) StepWarning(ctx context.Context, step plan.Step, warning string) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	message := fmt.Sprintf("%s: %s", step.Name, warning)
	reporter.warnings = append(reporter.warnings, message)

	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Warning.Render("!"), reporter.styles.WarningText.Render(message))
}

func (reporter *PlanReporter) StepSkipped(ctx context.Context, step plan.Step, reason string) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	if reason == "" {
		reason = "skipped"
	}

	fmt.Fprintf(reporter.out, "%s %s %s\n", reporter.styles.Skipped.Render("−"), step.Name, reporter.styles.Muted.Render("("+reason+")"))
}

func (reporter *PlanReporter) StepSuccess(ctx context.Context, result plan.StepResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	icon := reporter.styles.Success.Render("✓")
	if result.Status == plan.StatusWarning {
		icon = reporter.styles.Warning.Render("!")
	}

	fmt.Fprintf(reporter.out, "%s %s %s\n", icon, result.Name, reporter.styles.Muted.Render(formatDuration(result.Duration)))
}

func (reporter *PlanReporter) StepFailure(ctx context.Context, result plan.StepResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	message := result.Error
	if message == "" {
		message = "step failed"
	}

	reporter.errors = append(reporter.errors, fmt.Sprintf("%s: %s", result.Name, message))

	fmt.Fprintf(reporter.errOut, "%s %s %s\n", reporter.styles.Failure.Render("✗"), result.Name, reporter.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Failure.Render("error:"), message)

	if len(result.OutputTail) > 0 {
		reporter.printOutputTail(result.OutputTail)
	}
}

func (reporter *PlanReporter) RollbackStart(ctx context.Context, failed plan.StepResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintln(reporter.errOut)
	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Warning.Render("rollback"), reporter.styles.Muted.Render("after failed step: "+failed.Name))
}

func (reporter *PlanReporter) RollbackStepStart(ctx context.Context, step plan.Step) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Pending.Render("→"), step.Name)
}

func (reporter *PlanReporter) RollbackStepSuccess(ctx context.Context, result plan.ActionResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintf(reporter.errOut, "%s %s %s\n", reporter.styles.Success.Render("✓"), result.StepName, reporter.styles.Muted.Render(formatDuration(result.Duration)))
}

func (reporter *PlanReporter) RollbackStepFailure(ctx context.Context, result plan.ActionResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	message := result.Error
	if message == "" {
		message = "rollback failed"
	}

	reporter.errors = append(reporter.errors, fmt.Sprintf("rollback %s: %s", result.StepName, message))
	fmt.Fprintf(reporter.errOut, "%s rollback %s %s\n", reporter.styles.Failure.Render("✗"), result.StepName, reporter.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Failure.Render("error:"), message)
}

func (reporter *PlanReporter) CleanupStart(ctx context.Context, failed plan.StepResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintln(reporter.errOut)
	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Warning.Render("cleanup"), reporter.styles.Muted.Render("after failed step: "+failed.Name))
}

func (reporter *PlanReporter) CleanupStepStart(ctx context.Context, step plan.Step) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Pending.Render("→"), step.Name)
}

func (reporter *PlanReporter) CleanupStepSuccess(ctx context.Context, result plan.ActionResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintf(reporter.errOut, "%s %s %s\n", reporter.styles.Success.Render("✓"), result.StepName, reporter.styles.Muted.Render(formatDuration(result.Duration)))
}

func (reporter *PlanReporter) CleanupStepFailure(ctx context.Context, result plan.ActionResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	message := result.Error
	if message == "" {
		message = "cleanup failed"
	}

	reporter.errors = append(reporter.errors, fmt.Sprintf("cleanup %s: %s", result.StepName, message))
	fmt.Fprintf(reporter.errOut, "%s cleanup %s %s\n", reporter.styles.Failure.Render("✗"), result.StepName, reporter.styles.Muted.Render(formatDuration(result.Duration)))
	fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Failure.Render("error:"), message)
}

func (reporter *PlanReporter) PlanSuccess(ctx context.Context, result plan.PlanResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintln(reporter.out)
	reporter.printWarnings()
	fmt.Fprintf(reporter.out, "%s %s %s\n", reporter.styles.Success.Render("✓"), reporter.styles.SuccessText.Render(result.Name+" complete"), reporter.styles.Muted.Render(formatDuration(result.Duration)))
}

func (reporter *PlanReporter) PlanFailure(ctx context.Context, result plan.PlanResult) {
	reporter.mu.Lock()
	defer reporter.mu.Unlock()

	fmt.Fprintln(reporter.errOut)
	reporter.printWarnings()
	reporter.printErrors()
	fmt.Fprintf(reporter.errOut, "%s %s %s\n", reporter.styles.Failure.Render("✗"), reporter.styles.FailureText.Render(result.Name+" failed"), reporter.styles.Muted.Render(formatDuration(result.Duration)))
}

func (reporter *PlanReporter) printOutputTail(lines []string) {
	fmt.Fprintln(reporter.errOut)
	fmt.Fprintln(reporter.errOut, reporter.styles.Muted.Render("last output:"))

	for _, line := range lines {
		fmt.Fprintf(reporter.errOut, "%s %s\n", reporter.styles.Muted.Render("│"), reporter.styles.Output.Render(line))
	}
}

func (reporter *PlanReporter) printWarnings() {
	if len(reporter.warnings) == 0 {
		return
	}

	fmt.Fprintln(reporter.errOut, reporter.styles.Warning.Render("warnings:"))

	for _, warning := range reporter.warnings {
		fmt.Fprintf(reporter.errOut, "  %s %s\n", reporter.styles.Warning.Render("!"), warning)
	}

	fmt.Fprintln(reporter.errOut)
}

func (reporter *PlanReporter) printErrors() {
	if len(reporter.errors) == 0 {
		return
	}

	fmt.Fprintln(reporter.errOut, reporter.styles.Failure.Render("errors:"))

	for _, item := range reporter.errors {
		fmt.Fprintf(reporter.errOut, "  %s %s\n", reporter.styles.Failure.Render("✗"), item)
	}

	fmt.Fprintln(reporter.errOut)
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
