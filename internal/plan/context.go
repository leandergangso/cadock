package plan

import "context"

type Context struct {
	ctx    context.Context
	output func(line string)
	warn   func(message string)
}

func (c Context) Context() context.Context {
	return c.ctx
}

func (c Context) Output(line string) {
	if c.output == nil {
		return
	}
	c.output(line)
}

func (c Context) Warn(message string) {
	if c.warn == nil {
		return
	}
	c.warn(message)
}
