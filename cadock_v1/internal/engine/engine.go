package engine

import "github.com/leandergangso/cadock/internal/plan"

// Engine builds plans for Cadock commands.
type Engine struct {
	Reporter plan.Reporter
}

// New creates an engine.
func New(reporter plan.Reporter) *Engine {
	return &Engine{Reporter: reporter}
}
