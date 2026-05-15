package ui

import (
	"fmt"
	"io"
	"os"
	"time"

	"charm.land/bubbles/v2/spinner"
	"golang.org/x/term"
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
	currentStep *Step
	Theme       Theme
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
		Theme:    NewTheme(opts.NoColor),
	}
	file, ok := out.(*os.File)
	if ok {
		reporter.interactive = term.IsTerminal(int(file.Fd())) && os.Getenv("CI") == "" && !opts.Verbose
	}
	return reporter
}

func (r *Reporter) Close() {
	if r.currentStep != nil {
		r.currentStep.aborted()
		r.currentStep = nil
	}
}

func (r *Reporter) completeCurrent() {
	if r.currentStep != nil {
		r.currentStep.success()
		r.currentStep = nil
	}
}

func (r *Reporter) Step(format string, args ...any) *Step {
	r.completeCurrent()
	name := fmt.Sprintf(format, args...)
	step := &Step{
		reporter: r,
		name:     name,
		started:  time.Now(),
		spinner: spinner.New(
			spinner.WithSpinner(spinner.MiniDot),
			spinner.WithStyle(r.Theme.Pending),
		),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
	r.currentStep = step
	if r.interactive {
		hideCursor(r.out)
		go step.run()
		return step
	}
	fmt.Fprintf(r.out, "%s %s\n", r.Theme.Pending.Render(iconPending), name)
	return step
}

func (r *Reporter) Start(format string, args ...any) {
	r.completeCurrent()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.Theme.Default.
		MarginTop(1).
		Underline(true).
		Render(msg),
	)
}

func (r *Reporter) Section(format string, args ...any) {
	r.completeCurrent()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.Theme.Pending.
		PaddingTop(1).
		Render(msg),
	)
}

func (r *Reporter) Success(format string, args ...any) {
	r.completeCurrent()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(r.out, r.Theme.Success.
		PaddingTop(1).
		Render(fmt.Sprintf("%s %s", iconSuccess, msg)),
	)
}

func (r *Reporter) Failed(err error) error {
	if r.currentStep != nil {
		//name := r.currentStep.name
		err = r.currentStep.failed(err)
		//fmt.Fprintf(r.out, "%s Failed to run: %s\n", r.theme.Failure.PaddingTop(1).Render(iconFailure), name)
		fmt.Fprintf(r.out, "\n")
		r.currentStep = nil
	}
	return err
}
