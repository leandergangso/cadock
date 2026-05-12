package workflow

import "github.com/leandergangso/cadock/internal/ui"

type workflow struct {
	reporter *ui.Reporter
}

func New(reporter *ui.Reporter) workflow {
	return workflow{
		reporter,
	}
}
