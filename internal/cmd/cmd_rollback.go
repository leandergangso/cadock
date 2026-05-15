package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newRollbackCmd(*globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rollback [service]",
		Short: "Rollback services to previous version",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			//var serviceName string
			//if len(args) == 1 {
			//	serviceName = args[0]
			//}
			//reporter := newReporter(cmd, global)
			//defer reporter.Close()
			//err := workflow.New(reporter).RunRollback(cmd.Context(), global.ConfigPath, serviceName)
			//if err != nil {
			//	return reporter.Failed(err)
			//}
			//reporter.Success("Rollback completed")
			ui.Warn("not implemented")
			return nil
		},
	}

	return cmd
}
