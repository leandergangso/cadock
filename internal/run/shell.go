package run

import (
	"errors"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

type streamWriter struct {
	mu     sync.Mutex
	text   strings.Builder
	line   strings.Builder
	output OutputFn
}

func newStreamWriter(output OutputFn) *streamWriter {
	return &streamWriter{
		output: output,
	}
}

func (w *streamWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.text.Write(p)

	for _, b := range p {
		if b == '\r' || b == '\n' {
			w.emitLineLocked()
			continue
		}

		w.line.WriteByte(b)
	}

	return len(p), nil
}

func (w *streamWriter) Text() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.text.String()
}

func (w *streamWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.line.Len() > 0 {
		w.emitLineLocked()
	}
}

func (w *streamWriter) emitLineLocked() {
	if w.output != nil {
		w.output(w.line.String())
	}
	w.line.Reset()
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}

	var exitErr *exec.ExitError
	ok := errors.As(err, &exitErr)
	if ok {
		status, statusOK := exitErr.Sys().(syscall.WaitStatus)
		if statusOK {
			return status.ExitStatus()
		}
	}

	return 1
}
