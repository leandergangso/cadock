package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
)

// newReporter creates the default terminal reporter for plan execution.
func newReporter(flags *GlobalFlags) *ui.PlanReporter {
	return ui.NewPlanReporter(
		ui.WithVerbose(flags.Verbose),
		ui.WithNoColor(flags.NoColor),
	)
}
