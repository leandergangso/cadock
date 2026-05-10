package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/leandergangso/cadock/internal/plan"
)

var _ plan.Reporter = (*PlanReporter)(nil)

const (
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	clearLine  = "\r\033[K"
)

// PlanReporter renders plan execution to the terminal.
//
// Default mode shows a spinner while a step runs and prints one final line per
// step. Verbose mode disables the spinner and streams command output.
type PlanReporter struct {
	out     io.Writer
	verbose bool
	noColor bool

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
		out: os.Stdout,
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

// Close stops active terminal state such as the spinner.
//
// Call this with defer from command execution to make sure the cursor is shown
// again after normal command failures.
func (r *PlanReporter) Close() {
	r.stopSpinner()
}

// PlanStart renders the plan header.
func (r *PlanReporter) PlanStart(plan plan.Plan) {
	fmt.Fprintln(r.out, r.styles.Title.Render(plan.Name))
	fmt.Fprintln(r.out)
}

// PlanSuccess renders the success summary.
func (r *PlanReporter) PlanSuccess(result plan.PlanResult) {
	r.stopSpinner()

	if len(r.warnings) > 0 {
		r.printWarnings()
	}

	fmt.Fprintf(
		r.out,
		"\n%s %s %s\n",
		r.styles.Success.Render("✓"),
		r.styles.SuccessText.Render(result.Name+" complete"),
		r.styles.Muted.Render(formatDuration(result.Duration)),
	)
}

// PlanFailure renders the failure summary.
func (r *PlanReporter) PlanFailure(result plan.PlanResult) {
	r.stopSpinner()

	if len(r.warnings) > 0 {
		r.printWarnings()
	}
	if len(r.errors) > 0 {
		r.printErrors()
	}

	fmt.Fprintf(
		r.out,
		"\n%s %s %s\n",
		r.styles.Failure.Render("✗"),
		r.styles.FailureText.Render(result.Name+" failed"),
		r.styles.Muted.Render(formatDuration(result.Duration)),
	)
}

// StepStart renders a running step.
func (r *PlanReporter) StepStart(step plan.StepSpec) {
	if r.verbose {
		fmt.Fprintf(
			r.out,
			"%s %s\n",
			r.styles.Pending.Render("→"),
			step.Name,
		)
		return
	}
	r.startSpinner(step.Name)
}

// StepOutput renders command output in verbose mode.
func (r *PlanReporter) StepOutput(_ plan.StepSpec, line string) {
	if !r.verbose {
		return
	}
	fmt.Fprintf(
		r.out,
		"%s %s\n",
		r.styles.Muted.Render("│"),
		r.styles.Output.Render(line),
	)
}

// StepSkipped renders a skipped step.
func (r *PlanReporter) StepSkipped(step plan.StepSpec, reason string) {
	r.stopSpinner()

	if reason == "" {
		reason = "skipped"
	}

	fmt.Fprintf(
		r.out,
		"%s %s %s\n",
		r.styles.Skipped.Render("−"),
		step.Name,
		r.styles.Muted.Render("("+reason+")"),
	)
}

// StepSuccess renders a successful step.
func (r *PlanReporter) StepSuccess(result plan.StepResult) {
	r.stopSpinner()

	icon := r.styles.Success.Render("✓")
	if result.Status == plan.StatusWarning {
		icon = r.styles.Warning.Render("!")
	}

	if r.verbose {
		fmt.Fprintf(
			r.out,
			"%s %s\n",
			icon,
			r.styles.Muted.Render(formatDuration(result.Duration)),
		)
		return
	}

	fmt.Fprintf(
		r.out,
		"%s %s %s\n",
		icon,
		result.Name,
		r.styles.Muted.Render(formatDuration(result.Duration)),
	)
}

// StepWarning renders a warning and persists it for the summary.
func (r *PlanReporter) StepWarning(step plan.StepSpec, warning string) {
	r.stopSpinner()

	message := warning
	if step.Name != "" {
		message = step.Name + ": " + warning
	}
	r.warnings = append(r.warnings, message)

	if r.verbose {
		fmt.Fprintf(
			r.out,
			"%s %s %s\n",
			r.styles.Muted.Render("│"),
			r.styles.Warning.Render("!"),
			r.styles.WarningText.Render(warning),
		)
	}
}

// StepFailure renders a failed step and its output tail.
func (r *PlanReporter) StepFailure(result plan.StepResult) {
	r.stopSpinner()

	message := result.Error
	if message == "" {
		message = "step failed"
	}

	r.errors = append(r.errors, result.Name+": "+message)

	fmt.Fprintf(
		r.out,
		"%s %s %s\n",
		r.styles.Failure.Render("✗"),
		result.Name,
		r.styles.Muted.Render(formatDuration(result.Duration)),
	)

	fmt.Fprintf(r.out, "%s %s\n", r.styles.Failure.Render("error:"), message)

	if len(result.OutputTail) > 0 && !r.verbose {
		r.printOutputTail(result.OutputTail)
	}
}

// RollbackStart renders the beginning of undo work.
func (r *PlanReporter) RollbackStart(failed plan.StepResult) {
	r.stopSpinner()

	fmt.Fprintln(r.out)
	fmt.Fprintf(
		r.out,
		"%s %s\n",
		r.styles.WarningText.Render("rollback on failed step:"),
		r.styles.Muted.Render(failed.Name),
	)
}

// RollbackStepStart renders a pending undo step.
func (r *PlanReporter) RollbackStepStart(result plan.StepSpec) {
	if r.verbose {
		fmt.Fprintf(r.out, "%s %s\n", r.styles.Pending.Render("→"), "Rollback "+result.Name)
		return
	}
	r.startSpinner("Rollback " + result.Name)
}

// RollbackStepSuccess renders a successful undo step.
func (r *PlanReporter) RollbackStepSuccess(result plan.RollbackResult) {
	r.stopSpinner()

	icon := r.styles.Success.Render("✓")
	if result.Status == plan.StatusWarning {
		icon = r.styles.Warning.Render("!")
	}

	if r.verbose {
		fmt.Fprintf(
			r.out,
			"%s %s\n",
			icon,
			r.styles.Muted.Render(formatDuration(result.Duration)),
		)
		return
	}

	fmt.Fprintf(
		r.out,
		"%s %s %s\n",
		icon,
		"Rollback "+result.StepName,
		r.styles.Muted.Render(formatDuration(result.Duration)),
	)
}

// RollbackStepFailure renders a failed undo step.
func (r *PlanReporter) RollbackStepFailure(result plan.RollbackResult) {
	r.stopSpinner()

	message := result.Error
	if message == "" {
		message = "rollback failed"
	}

	r.errors = append(r.errors, "rollback "+result.StepName+": "+message)

	fmt.Fprintf(
		r.out,
		"%s %s %s\n",
		r.styles.Failure.Render("✗"),
		"Rollback "+result.StepName,
		r.styles.Muted.Render(formatDuration(result.Duration)),
	)

	fmt.Fprintf(r.out, "%s %s\n", r.styles.Failure.Render("error:"), message)
}

func (r *PlanReporter) startSpinner(message string) {
	r.stopSpinner()

	model := spinner.New(
		spinner.WithSpinner(spinner.MiniDot),
		spinner.WithStyle(r.styles.Pending),
	)

	state := &spinnerState{
		message: message,
		model:   model,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}

	r.spinner = state

	fmt.Fprint(r.out, hideCursor)
	go r.runSpinner(state)
}

func (r *PlanReporter) stopSpinner() {
	if r.spinner == nil {
		return
	}

	close(r.spinner.stop)
	<-r.spinner.done

	r.spinner = nil
}

func (r *PlanReporter) runSpinner(state *spinnerState) {
	ticker := time.NewTicker(time.Millisecond * 100)
	defer ticker.Stop()
	defer close(state.done)

	r.renderSpinner(state)

	for {
		select {
		case <-state.stop:
			fmt.Fprint(r.out, clearLine+showCursor)
			return

		case <-ticker.C:
			message := state.model.Tick()
			state.model, _ = state.model.Update(message)
			r.renderSpinner(state)
		}
	}
}

func (r *PlanReporter) renderSpinner(state *spinnerState) {
	fmt.Fprintf(r.out, "%s%s %s", clearLine, state.model.View(), state.message)
}

type spinnerState struct {
	message string
	model   spinner.Model
	stop    chan struct{}
	done    chan struct{}
}

func (r *PlanReporter) printOutputTail(lines []string) {
	fmt.Fprintln(r.out)
	fmt.Fprintln(r.out, "last output:")

	for _, msg := range lines {
		fmt.Fprintf(
			r.out,
			"%s %s\n",
			r.styles.Muted.Render("│"),
			r.styles.Output.Render(msg),
		)
	}
}

func (r *PlanReporter) printWarnings() {
	fmt.Fprintln(r.out)
	fmt.Fprintln(r.out, r.styles.Warning.Render("warnings:"))

	for _, msg := range r.warnings {
		fmt.Fprintf(
			r.out,
			"  %s %s\n",
			r.styles.Warning.Render("!"),
			msg,
		)
	}
}

func (r *PlanReporter) printErrors() {
	fmt.Fprintln(r.out)
	fmt.Fprintln(r.out, r.styles.Failure.Render("errors:"))

	for _, msg := range r.errors {
		msg = strings.ReplaceAll(msg, "\n", ", ")
		fmt.Fprintf(
			r.out,
			"  %s %s\n",
			r.styles.Failure.Render("✗"),
			msg,
		)
	}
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
	Success     lipgloss.Style
	SuccessText lipgloss.Style
	Warning     lipgloss.Style
	WarningText lipgloss.Style
	Failure     lipgloss.Style
	FailureText lipgloss.Style
	Output      lipgloss.Style
	Muted       lipgloss.Style
	Pending     lipgloss.Style
	Skipped     lipgloss.Style
}

func newPlanStyles(noColor bool) planStyles {
	if noColor {
		return planStyles{
			Title:       lipgloss.NewStyle().Bold(true),
			Success:     lipgloss.NewStyle(),
			SuccessText: lipgloss.NewStyle().Bold(true),
			Warning:     lipgloss.NewStyle(),
			WarningText: lipgloss.NewStyle(),
			Failure:     lipgloss.NewStyle(),
			FailureText: lipgloss.NewStyle().Bold(true),
			Output:      lipgloss.NewStyle(),
			Muted:       lipgloss.NewStyle(),
			Pending:     lipgloss.NewStyle(),
			Skipped:     lipgloss.NewStyle(),
		}
	}

	return planStyles{
		Title:       lipgloss.NewStyle().Bold(true),
		Success:     lipgloss.NewStyle().Foreground(lipgloss.Color("#7EDC8A")),
		SuccessText: lipgloss.NewStyle().Foreground(lipgloss.Color("#7EDC8A")).Bold(true),
		Warning:     lipgloss.NewStyle().Foreground(lipgloss.Color("#DDB36B")),
		WarningText: lipgloss.NewStyle().Foreground(lipgloss.Color("#DDB36B")),
		Failure:     lipgloss.NewStyle().Foreground(lipgloss.Color("#D86B6B")),
		FailureText: lipgloss.NewStyle().Foreground(lipgloss.Color("#D86B6B")).Bold(true),
		Pending:     lipgloss.NewStyle().Foreground(lipgloss.Color("#6BA3DD")),
		Output:      lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")),
		Muted:       lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")),
		Skipped:     lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")),
	}
}
