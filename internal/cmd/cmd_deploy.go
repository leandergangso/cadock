package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newDeployCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		allowDirty bool
		tag        string
	}

	cmd := &cobra.Command{
		Use:   "deploy [service]",
		Short: "Build, push, and deploy services",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: remove service arg
			var service string
			if len(args) == 1 {
				service = args[0]
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.RunDeploy(cmd.Context(), file, service, flags.tag, flags.allowDirty)
		},
	}

	cmd.Flags().BoolVar(&flags.allowDirty, "dirty", false, "allow deploying a dirty git working tree")
	cmd.Flags().StringVar(&flags.tag, "tag", "", "deploy an existing registry image tag instead of building from git")

	return cmd
}
