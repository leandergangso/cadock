package cmd

import (
	"fmt"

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
		Use:   "deploy",
		Short: "Build, push, and deploy services",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("expected no arguments, got %d", len(args))
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.RunDeploy(cmd.Context(), file, flags.tag, flags.allowDirty)
		},
	}

	cmd.Flags().BoolVar(&flags.allowDirty, "dirty", false, "allow deploying a dirty git working tree")
	cmd.Flags().StringVar(&flags.tag, "tag", "", "deploy an existing registry image tag instead of building from git")

	return cmd
}
