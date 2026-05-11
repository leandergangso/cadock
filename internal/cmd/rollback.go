package cmd

import (
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newRollbackCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		Service string
		//Host            string
		//Group           string
	}

	cmd := &cobra.Command{
		Use:   "rollback [service]",
		Short: "Rollback services to last good version",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				flags.Service = args[0]
			}
			reporter := newReporter(cmd, global)
			defer reporter.Close()
			return workflow.Rollback(cmd.Context(), reporter, global.ConfigPath, flags.Service)
		},
	}

	cmd.Flags().StringVar(&flags.Service, "service", "", "service to deploy")
	//cmd.Flags().StringVar(&flags.Host, "host", "", "limit to one SSH host")
	//cmd.Flags().StringVar(&flags.Group, "group", "", "limit to one server group")

	return cmd
}
