package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/leandergangso/cadock/internal/run"
)

type Reporter struct {
	out         io.Writer
	mu          sync.Mutex
	currentStep *Step
	Theme       Theme
}

func NewReporter(out io.Writer) *Reporter {
	if out == nil {
		out = os.Stderr
	}

	reporter := &Reporter{
		out:   out,
		Theme: NewTheme(),
	}
	return reporter
}

func (r *Reporter) Output() run.OutputFn {
	return func(line string) {
		r.mu.Lock()
		step := r.currentStep
		r.mu.Unlock()
		if step != nil {
			step.Output(line)
			return
		}
		fmt.Fprintf(r.out, "%s %s\n", r.Theme.Muted.Render(iconLog), r.Theme.Muted.Render(line))
	}
}

func (r *Reporter) Close() {
	r.mu.Lock()
	step := r.currentStep
	r.mu.Unlock()
	if step != nil {
		step.aborted()
	}
}

func (r *Reporter) completeCurrent() {
	r.mu.Lock()
	step := r.currentStep
	r.mu.Unlock()
	if step != nil {
		step.complete()
		fmt.Fprintln(r.out)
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
	r.mu.Lock()
	r.currentStep = step
	r.mu.Unlock()
	fmt.Fprintln(r.out, r.Theme.Pending.Render(fmt.Sprintf("%s %s", iconPending, name)))
	return step
}

func (r *Reporter) Failed(err error) error {
	r.mu.Lock()
	step := r.currentStep
	r.mu.Unlock()
	if step != nil {
		err = step.failed(err)
	}
	return err
}

type Step struct {
	reporter *Reporter
	name     string
	started  time.Time
	mu       sync.Mutex
	stopped  bool
}

func (s *Step) Output(line string) {
	line = strings.TrimRight(line, "\n")
	if strings.TrimSpace(line) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.Theme.Muted.Render(iconLog), s.reporter.Theme.Muted.Render(line))
}

func (s *Step) Info(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	s.Output(message)
}

func (s *Step) Warn(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", s.reporter.Theme.Muted.Render(iconLog), s.reporter.Theme.Warning.Render(iconWarning), message)
}

func (s *Step) complete() {
	s.stop()
	s.reporter.clearCurrentStep(s)
	fmt.Fprintf(s.reporter.out, "%s\n", s.reporter.Theme.Pending.Render(iconSuccess))
}

func (s *Step) failed(err error) error {
	if err == nil {
		s.complete()
		return nil
	}
	s.stop()
	duration := time.Since(s.started)
	s.reporter.clearCurrentStep(s)
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", s.reporter.Theme.Failure.Render(iconFailure), s.name, s.reporter.Theme.Muted.Render(formatDuration(duration)))
	fmt.Fprintf(s.reporter.out, "%s %v\n", s.reporter.Theme.Failure.Render("  error:"), err)
	return &ReporterError{
		Err:  err,
		Code: 1,
	}
}

func (s *Step) aborted() {
	s.stop()
	duration := time.Since(s.started)
	s.reporter.clearCurrentStep(s)
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", s.reporter.Theme.Warning.Render(iconAborted), s.name, s.reporter.Theme.Muted.Render(formatDuration(duration)))
}

func (s *Step) stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	s.mu.Unlock()
}

func (r *Reporter) clearCurrentStep(step *Step) {
	r.mu.Lock()
	if r.currentStep == step {
		r.currentStep = nil
	}
	r.mu.Unlock()
}

func formatDuration(duration time.Duration) string {
	if duration < 0 {
		duration = 0
	}
	return fmt.Sprintf("%.1fs", duration.Seconds())
}

type ReporterError struct {
	Err  error
	Code int
}

func (e *ReporterError) Error() string {
	if e.Err == nil {
		return "reported error"
	}
	return e.Err.Error()
}

func (e *ReporterError) Unwrap() error {
	return e.Err
}

func (e *ReporterError) ExitCode() int {
	if e.Code == 0 {
		return 1
	}
	return e.Code
}
