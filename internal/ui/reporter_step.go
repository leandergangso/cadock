package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Step struct {
	reporter *Reporter
	name     string
	started  time.Time
	mu       sync.Mutex
	warned   bool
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
	fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.Theme.Muted.Render(iconLog), s.reporter.Theme.Default.Render(line))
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
	s.warned = true
	fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.Theme.Warning.Render(iconWarning), s.reporter.Theme.Warning.Render(message))
}

func (s *Step) success() {
	s.stop()
	duration := time.Since(s.started)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reporter.currentStep == s {
		s.reporter.currentStep = nil
	}
	icon := s.reporter.Theme.Success.Render(iconSuccess)
	if s.warned {
		icon = s.reporter.Theme.Warning.Render(iconWarning)
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", icon, s.name, s.reporter.Theme.Muted.Render(formatDuration(duration)))
}

func (s *Step) failed(err error) error {
	if err == nil {
		s.success()
		return nil
	}
	s.stop()
	duration := time.Since(s.started)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reporter.currentStep == s {
		s.reporter.currentStep = nil
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", s.reporter.Theme.Failure.Render(iconFailure), s.name, s.reporter.Theme.Muted.Render(formatDuration(duration)))
	fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.Theme.Failure.Render("  error:"), err)
	return &ReporterError{
		Err:  err,
		Code: 1,
	}
}

func (s *Step) aborted() {
	s.stop()
	duration := time.Since(s.started)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reporter.currentStep == s {
		s.reporter.currentStep = nil
	}
	fmt.Fprintf(
		s.reporter.out,
		"%s %s %s\n",
		s.reporter.Theme.Warning.Render(iconAborted),
		s.name,
		s.reporter.Theme.Muted.Render(formatDuration(duration)),
	)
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

func formatDuration(duration time.Duration) string {
	if duration < 0 {
		duration = 0
	}
	return fmt.Sprintf("%.1fs", duration.Seconds())
}
