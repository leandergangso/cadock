package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newDeployCmd(global *globalFlags) *cobra.Command {
	var opts workflow.DeployOptions

	cmd := &cobra.Command{
		Use:   "deploy [service]",
		Short: "Build, push, and deploy services",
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
			reporter := ui.NewReporter()
			defer reporter.Close()
			err = workflow.New(reporter).RunDeploy(cmd.Context(), file, global.ConfigPath, service, opts)
			if err != nil {
				return reporter.Failed(err)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&opts.AllowDirty, "dirty", false, "allow deploying a dirty git working tree")
	cmd.Flags().StringVar(&opts.ImageTag, "tag", "", "deploy an existing registry image tag instead of building a new one")

	return cmd
}
