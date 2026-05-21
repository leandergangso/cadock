package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newStatusCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [service]",
		Short: "Show deployed containers",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var service string
			if len(args) == 1 {
				service = args[0]
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(nil).RunStatus(cmd.Context(), file, service)
		},
	}

	return cmd
}
