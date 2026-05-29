package run

import (
	"strings"
	"sync"
)

type lineWriter struct {
	mu     sync.Mutex
	text   strings.Builder
	line   strings.Builder
	output OutputFn
}

func newLineWriter(output OutputFn) *lineWriter {
	return &lineWriter{
		output: output,
	}
}

func (w *lineWriter) Write(p []byte) (int, error) {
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

func (w *lineWriter) Text() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.text.String()
}

func (w *lineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.line.Len() > 0 {
		w.emitLineLocked()
	}
}

func (w *lineWriter) emitLineLocked() {
	if w.output != nil {
		w.output(w.line.String())
	}
	w.line.Reset()
}
