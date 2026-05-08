package plan

import "context"

// Context is passed to every plan step.
//
// It wraps context.Context and exposes output helpers used by command runners.
type Context struct {
	context.Context
	output func(line string)
	warn   func(message string)
}

// Output records command output for the active step.
func (c Context) Output(line string) {
	if c.output == nil {
		return
	}

	c.output(line)
}

// Warn records a warning for the active step.
func (c Context) Warn(message string) {
	if c.warn == nil {
		return
	}

	c.warn(message)
}
