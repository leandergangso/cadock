package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// DemoPlanFlags contains flags for the demo plan command.
type DemoPlanFlags struct {
	FailAt string
	Warn   bool
}

// newDemoCmd creates commands for demonstrating Cadock internals.
func newDemoCmd(global *GlobalFlags) *cobra.Command {
	command := &cobra.Command{
		Use:   "demo",
		Short: "Run Cadock demos",
	}

	command.AddCommand(newDemoPlanCmd(global))

	return command
}

// newDemoPlanCmd creates a fake plan for inspecting output behavior.
func newDemoPlanCmd(global *GlobalFlags) *cobra.Command {
	flags := &DemoPlanFlags{}

	command := &cobra.Command{
		Use:   "plan",
		Short: "Run a demo deployment plan",
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := ui.NewPlanReporter(
				ui.WithOutput(cmd.OutOrStdout()),
				ui.WithErrorOutput(cmd.ErrOrStderr()),
				ui.WithVerbose(global.Verbose),
				ui.WithNoColor(global.NoColor),
			)

			return engine.DemoPlan(cmd.Context(), flags.FailAt, flags.Warn, reporter)
		},
	}

	command.Flags().StringVar(&flags.FailAt, "fail-at", "", "step id to fail")
	command.Flags().BoolVar(&flags.Warn, "warn", false, "emit a warning during the plan")

	return command
}
