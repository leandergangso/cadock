package cmd

// DEL: this is just a dev demo

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

// DemoPlanFlags contains flags for the demo plan command.
type DemoPlanFlags struct {
	FailAt string
	Warn   bool
}

// newDemoCmd creates commands for demonstrating Cadock internals.
func newDemoCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "demo",
		Short: "Run Cadock demos",
	}

	cmd.AddCommand(newDemoPlanCmd(global))

	return cmd
}

// newDemoPlanCmd creates a fake plan for inspecting output behavior.
func newDemoPlanCmd(global *globalFlags) *cobra.Command {
	var flags DemoPlanFlags

	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Run a demo deployment plan",
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := newPlanReporter(cmd, global)
			return engine.DemoPlan(cmd.Context(), flags.FailAt, flags.Warn, reporter)
		},
	}

	cmd.Flags().StringVar(&flags.FailAt, "fail-at", "", "step id to fail")
	cmd.Flags().BoolVar(&flags.Warn, "warn", false, "emit a warning during the plan")

	return cmd
}
