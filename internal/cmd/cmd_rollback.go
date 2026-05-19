package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newRollbackCmd(global *globalFlags) *cobra.Command {
	var server string

	cmd := &cobra.Command{
		Use:   "rollback <service>",
		Short: "Rollback services to previous version",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			reporter := newReporter(global)
			defer reporter.Close()
			reporter.Start("Rolling back service")
			err = workflow.New(reporter).RunRollback(cmd.Context(), file, args[0], server)
			if err != nil {
				return reporter.Failed(err)
			}
			reporter.Success("Rollback completed")
			return nil
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "limit rollback to one server")

	return cmd
}
