package cmd

import (
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newRollbackCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rollback [service]",
		Short: "Rollback services to previous version",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var serviceName string
			if len(args) == 1 {
				serviceName = args[0]
			}
			reporter := newReporter(cmd, global)
			defer reporter.Close()
			return workflow.New(reporter).RunRollback(cmd.Context(), global.ConfigPath, serviceName)
		},
	}

	return cmd
}
