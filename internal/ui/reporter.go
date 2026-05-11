package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

const (
	ansiHideCursor = "\x1b[?25l"
	ansiShowCursor = "\x1b[?25h"
	ansiClearLine  = "\r\033[K"
	ansiMoveUp     = "\033[%dA"
	ansiMoveDown   = "\033[1B"

	iconPending = "→"
	iconSuccess = "✓"
	iconWarning = "!"
	iconFailure = "✗"
	iconLog     = "│"
)

// ReporterOptions configures terminal reporting.
type ReporterOptions struct {
	Verbose  bool
	NoColor  bool
	LogLines int
}

// Reporter renders procedural command progress.
//
// It does not own workflow logic. The engine stays procedural and uses this
// only to show transparent progress to the user.
type Reporter struct {
	out         io.Writer
	verbose     bool
	interactive bool
	logLines    int
	styles      reporterStyles
	currentStep *Step
}

// NewReporter creates a terminal reporter.
//
// Interactive mode uses a compact spinner with a small live log window.
// Verbose mode prints full logs. Non-TTY/CI mode avoids cursor control.
func NewReporter(out io.Writer, opts ReporterOptions) *Reporter {
	if out == nil {
		out = os.Stderr
	}
	logLines := opts.LogLines
	if logLines <= 0 {
		logLines = 8
	}
	reporter := &Reporter{
		out:      out,
		verbose:  opts.Verbose,
		logLines: logLines,
		styles:   newReporterStyles(opts.NoColor),
	}
	file, ok := out.(*os.File)
	if ok {
		reporter.interactive = term.IsTerminal(int(file.Fd())) && os.Getenv("CI") == "" && !opts.Verbose
	}
	return reporter
}

// Close restores terminal state if a step is still active.
func (r *Reporter) Close() {
	if r.currentStep != nil {
		r.currentStep.stop()
		r.currentStep = nil
	}
}

// Step starts a user-visible operation.
func (r *Reporter) Step(format string, args ...any) *Step {
	if r.currentStep != nil {
		r.currentStep.stop()
	}
	name := fmt.Sprintf(format, args...)
	step := &Step{
		reporter: r,
		name:     name,
		started:  time.Now(),
		spinner: spinner.New(
			spinner.WithSpinner(spinner.MiniDot),
			spinner.WithStyle(r.styles.Pending),
		),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
	r.currentStep = step
	if r.interactive {
		fmt.Fprint(r.out, ansiHideCursor)
		go step.run()
		return step
	}
	fmt.Fprintf(r.out, "%s %s\n", r.styles.Pending.Render(iconPending), name)
	return step
}

// Info prints a neutral message outside a step.
func (r *Reporter) Info(format string, args ...any) {
	if r.currentStep != nil {
		r.currentStep.stop()
		r.currentStep = nil
	}
	fmt.Fprintf(r.out, "%s %s\n", r.styles.Pending.Render(iconPending), fmt.Sprintf(format, args...))
}

// Warn prints a warning outside a step.
func (r *Reporter) Warn(format string, args ...any) {
	if r.currentStep != nil {
		r.currentStep.stop()
		r.currentStep = nil
	}
	fmt.Fprintf(r.out, "%s %s\n", r.styles.Warning.Render("warn:"), fmt.Sprintf(format, args...))
}

// Step is a running user-visible operation.
type Step struct {
	reporter      *Reporter
	name          string
	started       time.Time
	mu            sync.Mutex
	logs          []string
	warnings      []string
	spinner       spinner.Model
	stopCh        chan struct{}
	doneCh        chan struct{}
	stopped       bool
	renderedLines int
}

// Output records command output for this step.
func (s *Step) Output(line string) {
	line = strings.TrimRight(line, "\r\n")
	if strings.TrimSpace(line) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logs = append(s.logs, line)
	if len(s.logs) > s.reporter.logLines {
		s.logs = s.logs[len(s.logs)-s.reporter.logLines:]
	}
	if s.reporter.verbose {
		fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.styles.Muted.Render(iconLog), s.reporter.styles.Output.Render(line))
		return
	}
	if s.reporter.interactive {
		s.render()
	}
}

// Info records an informational line inside this step.
func (s *Step) Info(format string, args ...any) {
	s.Output(fmt.Sprintf(format, args...))
}

// Warn records a warning inside this step.
func (s *Step) Warn(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	s.mu.Lock()
	s.warnings = append(s.warnings, message)
	s.mu.Unlock()
	//s.Log(s.reporter.styles.Warning.Render(labelWarning) + " " + s.reporter.styles.Muted.Render(message))
}

// Success completes the step successfully.
func (s *Step) Success() {
	s.stop()
	duration := time.Since(s.started)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reporter.currentStep == s {
		s.reporter.currentStep = nil
	}
	icon := s.reporter.styles.Success.Render(iconSuccess)
	if len(s.warnings) > 0 {
		icon = s.reporter.styles.Warning.Render(iconWarning)
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", icon, s.name, s.reporter.styles.Muted.Render(formatDuration(duration)))
	for _, warning := range s.warnings {
		fmt.Fprintf(s.reporter.out, "  %s %s\n", s.reporter.styles.Warning.Render("warn:"), warning)
	}
}

// Failed completes the step with an error and returns err unchanged.
func (s *Step) Failed(err error) error {
	if err == nil {
		s.Success()
		return nil
	}
	s.stop()
	duration := time.Since(s.started)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reporter.currentStep == s {
		s.reporter.currentStep = nil
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", s.reporter.styles.Failure.Render(iconFailure), s.name, s.reporter.styles.Muted.Render(formatDuration(duration)))
	fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.styles.Failure.Render("  error:"), err)
	if !s.reporter.verbose && len(s.logs) > 0 {
		fmt.Fprintln(s.reporter.out)
		fmt.Fprintln(s.reporter.out, s.reporter.styles.Output.Bold(true).Render("last output:"))
		for _, line := range s.logs {
			fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.styles.Muted.Render(iconLog), s.reporter.styles.Output.Render(line))
		}
	}
	return &ReportedError{
		Err:  err,
		Code: 1,
	}
}

func (s *Step) run() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	defer close(s.doneCh)
	s.mu.Lock()
	s.render()
	s.mu.Unlock()
	for {
		select {
		case <-s.stopCh:
			s.mu.Lock()
			s.clear()
			fmt.Fprint(s.reporter.out, ansiShowCursor)
			s.mu.Unlock()
			return
		case <-ticker.C:
			s.mu.Lock()
			message := s.spinner.Tick()
			model, _ := s.spinner.Update(message)
			s.spinner = model
			s.render()
			s.mu.Unlock()
		}
	}
}

func (s *Step) stop() {
	s.mu.Lock()
	if s.stopped || !s.reporter.interactive {
		s.stopped = true
		s.mu.Unlock()
		return
	}
	s.stopped = true
	close(s.stopCh)
	s.mu.Unlock()
	<-s.doneCh
}

func (s *Step) render() {
	s.clear()
	duration := formatDuration(time.Since(s.started))
	if duration != "" {
		fmt.Fprintf(
			s.reporter.out,
			"%s %s %s\n",
			s.spinner.View(),
			s.name,
			s.reporter.styles.Muted.Render(duration),
		)
	} else {
		fmt.Fprintf(s.reporter.out, "%s %s\n", s.spinner.View(), s.name)
	}

	s.renderedLines = 1
	for _, line := range s.logs {
		fmt.Fprintf(
			s.reporter.out,
			"%s %s\n",
			s.reporter.styles.Muted.Render(iconLog),
			s.reporter.styles.Output.Render(line),
		)
		s.renderedLines++
	}
}

func (s *Step) clear() {
	if s.renderedLines == 0 {
		return
	}
	fmt.Fprintf(s.reporter.out, ansiMoveUp, s.renderedLines)
	for index := 0; index < s.renderedLines; index++ {
		fmt.Fprint(s.reporter.out, ansiClearLine)
		if index < s.renderedLines-1 {
			fmt.Fprint(s.reporter.out, ansiMoveDown)
		}
	}
	if s.renderedLines > 1 {
		fmt.Fprintf(s.reporter.out, ansiMoveUp, s.renderedLines-1)
	}
	s.renderedLines = 0
}

func formatDuration(duration time.Duration) string {
	if duration < 0 {
		duration = 0
	}
	return fmt.Sprintf("%.1fs", duration.Seconds())
}

type reporterStyles struct {
	Pending lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Failure lipgloss.Style
	Muted   lipgloss.Style
	Output  lipgloss.Style
}

func newReporterStyles(noColor bool) reporterStyles {
	if noColor {
		return reporterStyles{
			Pending: lipgloss.NewStyle(),
			Success: lipgloss.NewStyle(),
			Warning: lipgloss.NewStyle(),
			Failure: lipgloss.NewStyle(),
			Muted:   lipgloss.NewStyle(),
			Output:  lipgloss.NewStyle(),
		}
	}
	return reporterStyles{
		Pending: lipgloss.NewStyle().Foreground(lipgloss.Color("#5FAFFF")),
		Success: lipgloss.NewStyle().Foreground(lipgloss.Color("#00D787")),
		Warning: lipgloss.NewStyle().Foreground(lipgloss.Color("#D7A550")),
		Failure: lipgloss.NewStyle().Foreground(lipgloss.Color("#D75F5F")),
		Muted:   lipgloss.NewStyle().Foreground(lipgloss.Color("#808080")),
		Output:  lipgloss.NewStyle(),
	}
}

// ReportedError marks an error as already shown to the user.
//
// Main/global error handling can use errors.As to avoid printing it again.
type ReportedError struct {
	Err  error
	Code int
}

// Error returns the wrapped error message.
func (e *ReportedError) Error() string {
	if e.Err == nil {
		return "reported error"
	}
	return e.Err.Error()
}

// Unwrap returns the wrapped error.
func (e *ReportedError) Unwrap() error {
	return e.Err
}

// ExitCode returns the process exit code.
func (e *ReportedError) ExitCode() int {
	if e.Code == 0 {
		return 1
	}
	return e.Code
}
