package ui

import (
	"fmt"
	"io"
	"os"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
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
	theme       Theme
	currentStep *Step
}

func NewReporter(out io.Writer, opts ReporterOptions) *Reporter {
	if out == nil {
		out = os.Stderr
	}
	logLines := opts.LogLines
	if logLines <= 0 {
		logLines = 9
	}

	reporter := &Reporter{
		out:      out,
		verbose:  opts.Verbose,
		logLines: logLines,
		theme:    NewTheme(opts.NoColor),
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
			spinner.WithStyle(r.theme.Styles.Pending),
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
	fmt.Fprintf(r.out, "%s %s\n", r.theme.Styles.Pending.Render(iconPending), name)
	return step
}

func (r *Reporter) Start(format string, args ...any) {
	r.Close()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.theme.Styles.Pending.
		PaddingTop(1).
		Border(lipgloss.RoundedBorder(), false, false, true, false).
		BorderForeground(r.theme.Colors.Muted).
		Render(msg),
	)
}

func (r *Reporter) Section(format string, args ...any) {
	r.Close()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.theme.Styles.Pending.
		PaddingTop(1).
		Render(msg),
	)
}

func (r *Reporter) Success(format string, args ...any) {
	r.Close()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.theme.Styles.Success.
		PaddingTop(1).
		Render(fmt.Sprintf("%s %s", iconSuccess, msg)),
	)
}
