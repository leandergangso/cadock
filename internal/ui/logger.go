package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
)

type Logger struct {
	verbose bool
	log     *log.Logger
	mu      sync.Mutex
	issues  []Issue
}

type Issue struct {
	Level   string
	Message string
}

type Step struct {
	logger  *Logger
	name    string
	started time.Time
}

var (
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	targetStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	stepStyle   = lipgloss.NewStyle().Bold(true)
)

func NewLogger(verbose bool) *Logger {
	l := log.NewWithOptions(os.Stderr, log.Options{ReportTimestamp: false})
	if verbose {
		l.SetLevel(log.DebugLevel)
	} else {
		l.SetLevel(log.InfoLevel)
	}
	return &Logger{verbose: verbose, log: l}
}

func (l *Logger) SetVerbose(verbose bool) {
	if l == nil {
		return
	}
	l.verbose = verbose
	if verbose {
		l.log.SetLevel(log.DebugLevel)
	} else {
		l.log.SetLevel(log.InfoLevel)
	}
}

func (l *Logger) Verbose() bool {
	return l != nil && l.verbose
}

func (l *Logger) Target(name string) {
	fmt.Fprintf(os.Stderr, "\n%s %s\n", targetStyle.Render("target"), name)
}

func (l *Logger) Step(name string) *Step {
	fmt.Fprintf(os.Stderr, "%s %s\n", mutedStyle.Render("→"), stepStyle.Render(name))
	return &Step{
		logger:  l,
		name:    name,
		started: time.Now(),
	}
}

func (s *Step) Done() {
	if s == nil || s.logger == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "%s %s %s\n", okStyle.Render("✓"), s.name, mutedStyle.Render(time.Since(s.started).Round(time.Millisecond).String()))
}

func (s *Step) Warn(msg string) {
	if s == nil || s.logger == nil {
		return
	}
	s.logger.Warn(msg)
}

func (s *Step) Fail(err error) {
	if s == nil || s.logger == nil || err == nil {
		return
	}
	s.logger.Error(err.Error())
}

func (l *Logger) Info(msg string, keyvals ...any) {
	if l == nil {
		return
	}
	l.log.Info(msg, keyvals...)
}

func (l *Logger) Debug(msg string, keyvals ...any) {
	if l == nil || !l.verbose {
		return
	}
	l.log.Debug(msg, keyvals...)
}

func (l *Logger) Warn(msg string, keyvals ...any) {
	if l == nil {
		return
	}
	l.log.Warn(msg, keyvals...)
	l.record("warning", msg)
}

func (l *Logger) Error(msg string, keyvals ...any) {
	if l == nil {
		return
	}
	l.log.Error(msg, keyvals...)
	l.record("error", msg)
}

func (l *Logger) record(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.issues = append(l.issues, Issue{Level: level, Message: msg})
}

func (l *Logger) CommandOutput(output string) {
	if l == nil || !l.verbose || strings.TrimSpace(output) == "" {
		return
	}
	fmt.Fprintln(os.Stderr, mutedStyle.Render(indent(strings.TrimRight(output, "\n"), "  │ ")))
}

func (l *Logger) TailOnFailure(output string, lines int) {
	if l == nil || strings.TrimSpace(output) == "" {
		return
	}
	if lines <= 0 {
		lines = 20
	}
	chunks := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(chunks) > lines {
		chunks = chunks[len(chunks)-lines:]
	}
	fmt.Fprintln(os.Stderr, mutedStyle.Render(indent(strings.Join(chunks, "\n"), "  │ ")))
}

func (l *Logger) Summary(w io.Writer) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.issues) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, stepStyle.Render("warnings/errors:"))
	for _, issue := range l.issues {
		prefix := warnStyle.Render("!")
		if issue.Level == "error" {
			prefix = errorStyle.Render("✗")
		}
		fmt.Fprintf(w, "%s %s\n", prefix, issue.Message)
	}
}

func indent(s, prefix string) string {
	if s == "" {
		return ""
	}
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
