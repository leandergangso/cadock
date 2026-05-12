package system

import "github.com/leandergangso/cadock/internal/run"

type System struct {
	runner run.Runner
}

func New(runner run.Runner) System {
	return System{runner}
}
