package ui

import (
	"fmt"
	"io"
	"os"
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

type ReporterOptions struct {
	Verbose  bool
	NoColor  bool
	LogLines int
}

type Reporter struct {
	out         io.Writer
	verbose     bool
	interactive bool
	logLines    int
	colors      reporterColors
	styles      reporterStyles
	currentStep *Step
}

func NewReporter(out io.Writer, opts ReporterOptions) *Reporter {
	if out == nil {
		out = os.Stderr
	}
	logLines := opts.LogLines
	if logLines <= 0 {
		logLines = 8
	}
	colors := newReporterColor(opts.NoColor)
	styles := newReporterStyles(colors)
	reporter := &Reporter{
		out:      out,
		verbose:  opts.Verbose,
		logLines: logLines,
		colors:   colors,
		styles:   styles,
	}
	file, ok := out.(*os.File)
	if ok {
		reporter.interactive = term.IsTerminal(int(file.Fd())) && os.Getenv("CI") == "" && !opts.Verbose
	}
	return reporter
}

func (r *Reporter) Close() {
	if r.currentStep != nil {
		r.currentStep.stop()
		r.currentStep = nil
	}
}

func (r *Reporter) Step(format string, args ...any) *Step {
	r.Close()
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

func (r *Reporter) Start(format string, args ...any) {
	r.Close()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.styles.Pending.
		PaddingTop(1).
		Border(lipgloss.RoundedBorder(), false, false, true, false).
		BorderForeground(r.colors.Muted).
		Render(msg),
	)
}

func (r *Reporter) Section(format string, args ...any) {
	r.Close()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.styles.Pending.
		PaddingTop(1).
		Render(msg),
	)
}

func (r *Reporter) Success(format string, args ...any) {
	r.Close()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.styles.Success.
		PaddingTop(1).
		Render(fmt.Sprintf("%s %s", iconSuccess, msg)),
	)
}

type reporterColors struct {
	Pending lipgloss.TerminalColor
	Success lipgloss.TerminalColor
	Warning lipgloss.TerminalColor
	Failure lipgloss.TerminalColor
	Muted   lipgloss.TerminalColor
	Output  lipgloss.TerminalColor
}

func newReporterColor(noColor bool) reporterColors {
	if noColor {
		return reporterColors{
			Pending: lipgloss.NoColor{},
			Success: lipgloss.NoColor{},
			Warning: lipgloss.NoColor{},
			Failure: lipgloss.NoColor{},
			Muted:   lipgloss.NoColor{},
			Output:  lipgloss.NoColor{},
		}
	}
	return reporterColors{
		Pending: lipgloss.Color("#5FAFFF"),
		Success: lipgloss.Color("#00D787"),
		Warning: lipgloss.Color("#D7A550"),
		Failure: lipgloss.Color("#D75F5F"),
		Muted:   lipgloss.Color("#A0A0A0"),
		Output:  lipgloss.NoColor{},
	}
}

type reporterStyles struct {
	Pending lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Failure lipgloss.Style
	Muted   lipgloss.Style
	Output  lipgloss.Style
}

func newReporterStyles(color reporterColors) reporterStyles {
	return reporterStyles{
		Pending: lipgloss.NewStyle().Foreground(color.Pending),
		Success: lipgloss.NewStyle().Foreground(color.Success),
		Warning: lipgloss.NewStyle().Foreground(color.Warning),
		Failure: lipgloss.NewStyle().Foreground(color.Failure),
		Muted:   lipgloss.NewStyle().Foreground(color.Muted),
		Output:  lipgloss.NewStyle(),
	}
}
