package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/leandergangso/cadock/internal/run"
)

var ErrReporter = errors.New("reported error")

type Reporter struct {
	out         io.Writer
	mu          sync.Mutex
	currentStep *Step
}

func NewReporter() *Reporter {
	reporter := &Reporter{
		out: os.Stderr,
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
		fmt.Fprintf(r.out, "%s %s\n", Theme.Muted.Render(iconLog), Theme.Muted.Render(line))
	}
}

func (r *Reporter) Close() {
	r.mu.Lock()
	step := r.currentStep
	r.mu.Unlock()
	if step != nil {
		step.complete()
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
	fmt.Fprintln(r.out, Theme.Pending.Render(fmt.Sprintf("%s %s", iconPending, name)))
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

func (r *Reporter) clearCurrentStep(step *Step) {
	r.mu.Lock()
	if r.currentStep == step {
		r.currentStep = nil
	}
	r.mu.Unlock()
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
	if line == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	fmt.Fprintf(s.reporter.out, "%s %s\n", Theme.Muted.Render(iconLog), Theme.Muted.Render(line))
}

func (s *Step) Warn(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", Theme.Muted.Render(iconLog), Theme.Warning.Render(iconWarning), message)
}

func (s *Step) complete() {
	s.stop()
	s.reporter.clearCurrentStep(s)
	fmt.Fprintf(s.reporter.out, "%s %s\n", Theme.Pending.Render(iconSuccess), Theme.Muted.Render("done"))
}

func (s *Step) failed(err error) error {
	if err == nil {
		s.complete()
		return nil
	}
	s.stop()
	duration := max(time.Since(s.started), 0)
	durationStr := fmt.Sprintf("%.1fs", duration.Seconds())
	s.reporter.clearCurrentStep(s)
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", Theme.Failure.Render(iconFailure), s.name, Theme.Muted.Render(durationStr))
	fmt.Fprintf(s.reporter.out, "%s %v\n", Theme.Failure.Render("  error:"), err)
	return fmt.Errorf("%w: %v", ErrReporter, err)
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
