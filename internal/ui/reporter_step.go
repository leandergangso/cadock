package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/spinner"
)

type Step struct {
	reporter *Reporter
	name     string
	started  time.Time
	mu       sync.Mutex
	logs     []string
	warnings []string
	stopped  bool
	spinner  spinner.Model
	stopCh   chan struct{}
	doneCh   chan struct{}
	lines    int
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
	s.logs = append(s.logs, line)
	if len(s.logs) > s.reporter.logLines {
		s.logs = s.logs[len(s.logs)-s.reporter.logLines:]
	}
	if s.reporter.verbose {
		fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.Theme.Muted.Render(iconLog), s.reporter.Theme.Muted.Render(line))
		return
	}
	if s.reporter.interactive {
		s.render()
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
	s.warnings = append(s.warnings, message)
	s.mu.Unlock()
	s.Output(s.reporter.Theme.Warning.Render("warn:") + " " + message)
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
	if len(s.warnings) > 0 {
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

func (s *Step) run() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	defer close(s.doneCh)

	s.mu.Lock()
	s.renderLocked()
	s.mu.Unlock()

	for {
		select {
		case <-s.stopCh:
			s.mu.Lock()
			s.clearLocked()
			showCursor(s.reporter.out)
			s.mu.Unlock()
			return
		case <-ticker.C:
			s.mu.Lock()
			if s.stopped {
				s.clearLocked()
				showCursor(s.reporter.out)
				s.mu.Unlock()
				return
			}
			message := s.spinner.Tick()
			model, _ := s.spinner.Update(message)
			s.spinner = model
			s.renderLocked()
			s.mu.Unlock()
		}
	}
}

func (s *Step) stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	if !s.reporter.interactive {
		s.mu.Unlock()
		return
	}
	close(s.stopCh)
	s.mu.Unlock()
	<-s.doneCh
}

func (s *Step) renderLocked() {
	s.clearLocked()
	duration := formatDuration(time.Since(s.started))
	fmt.Fprintf(
		s.reporter.out,
		"%s %s %s\n",
		s.spinner.View(),
		s.name,
		s.reporter.Theme.Muted.Render(duration),
	)

	s.lines = 1
	for _, line := range s.logs {
		fmt.Fprintf(
			s.reporter.out,
			"%s %s\n",
			s.reporter.Theme.Muted.Render(iconLog),
			s.reporter.Theme.Muted.Render(line),
		)
		s.lines++
	}
}

func (s *Step) render() {
	s.renderLocked()
}

func (s *Step) clearLocked() {
	clearLines(s.reporter.out, s.lines)
	s.lines = 0
}

func formatDuration(duration time.Duration) string {
	if duration < 0 {
		duration = 0
	}
	return fmt.Sprintf("%.1fs", duration.Seconds())
}
