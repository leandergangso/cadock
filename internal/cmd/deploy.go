package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newDeployCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		allowDirty bool
		latest     bool
		tag        string
	}

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Build, push, and deploy services",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.RunDeploy(cmd.Context(), file, flags.tag, flags.allowDirty, flags.latest)
		},
	}

	cmd.Flags().BoolVar(&flags.allowDirty, "dirty", false, "allow deploying a dirty git working tree")
	cmd.Flags().BoolVar(&flags.latest, "latest", false, "also tag and push built images as latest")
	cmd.Flags().StringVar(&flags.tag, "tag", "", "deploy an existing registry image tag instead of building from git")

	return cmd
}
