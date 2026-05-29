package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newUndeployCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "undeploy",
		Short: "Remove a project's Cadock-managed resources from servers",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.RunUndeploy(cmd.Context(), file)
		},
	}

	return cmd
}
