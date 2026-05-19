package ui

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/leandergangso/cadock/internal/run"
)

type ReporterOptions struct {
	NoColor bool
}

type Reporter struct {
	out         io.Writer
	currentStep *Step
	Theme       Theme
}

func NewReporter(out io.Writer, opts ReporterOptions) *Reporter {
	if out == nil {
		out = os.Stderr
	}

	reporter := &Reporter{
		out:   out,
		Theme: NewTheme(opts.NoColor),
	}
	return reporter
}

func (r *Reporter) Output() run.OutputFn {
	return func(line string) {
		if r.currentStep != nil {
			r.currentStep.Output(line)
			return
		}
		fmt.Fprintf(r.out, "%s %s\n", r.Theme.Muted.Render(iconLog), r.Theme.Default.Render(line))
	}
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
	}
	r.currentStep = step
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
		err = r.currentStep.failed(err)
		r.currentStep = nil
	}
	return err
}
