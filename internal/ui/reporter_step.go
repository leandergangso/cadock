package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/spinner"
)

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
		fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.theme.Muted.Render(iconLog), s.reporter.theme.Muted.Render(line))
		return
	}
	if s.reporter.interactive {
		s.render()
	}
}

func (s *Step) Info(format string, args ...any) {
	s.Output(fmt.Sprintf(format, args...))
}

func (s *Step) Warn(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	s.mu.Lock()
	s.warnings = append(s.warnings, message)
	s.mu.Unlock()
	s.Output(s.reporter.theme.Warning.Render("warn:") + " " + message)
	time.Sleep(time.Millisecond * 500)
}

func (s *Step) success() {
	s.stop()
	duration := time.Since(s.started)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reporter.currentStep == s {
		s.reporter.currentStep = nil
	}
	icon := s.reporter.theme.Success.Render(iconSuccess)
	if len(s.warnings) > 0 {
		icon = s.reporter.theme.Warning.Render(iconWarning)
	}
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", icon, s.name, s.reporter.theme.Muted.Render(formatDuration(duration)))
	if !s.reporter.verbose {
		for _, warning := range s.warnings {
			fmt.Fprintf(s.reporter.out, "  %s %s\n", s.reporter.theme.Warning.Render("warn:"), warning)
		}
	}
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
	fmt.Fprintf(s.reporter.out, "%s %s %s\n", s.reporter.theme.Failure.Render(iconFailure), s.name, s.reporter.theme.Muted.Render(formatDuration(duration)))
	fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.theme.Failure.Render("  error:"), err)
	if !s.reporter.verbose && len(s.logs) > 0 {
		fmt.Fprintln(s.reporter.out, s.reporter.theme.Default.Bold(true).Render("last output:"))
		for _, line := range s.logs {
			fmt.Fprintf(s.reporter.out, "%s %s\n", s.reporter.theme.Muted.Render(iconLog), s.reporter.theme.Default.Render(line))
		}
		fmt.Fprintln(s.reporter.out)
	}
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
		s.reporter.theme.Warning.Render(iconAborted),
		s.name,
		s.reporter.theme.Muted.Render(formatDuration(duration)),
	)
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
			s.reporter.theme.Muted.Render(duration),
		)
	} else {
		fmt.Fprintf(s.reporter.out, "%s %s\n", s.spinner.View(), s.name)
	}

	s.renderedLines = 1
	for _, line := range s.logs {
		fmt.Fprintf(
			s.reporter.out,
			"%s %s\n",
			s.reporter.theme.Muted.Render(iconLog),
			s.reporter.theme.Muted.Render(line),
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
