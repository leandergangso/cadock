package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newPlanReporter(cmd *cobra.Command, global *globalFlags) *ui.PlanReporter {
	return ui.NewPlanReporter(
		ui.WithOutput(cmd.ErrOrStderr()),
		ui.WithVerbose(global.Verbose),
		ui.WithNoColor(global.NoColor),
	)
}
