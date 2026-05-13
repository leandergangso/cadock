package cmd

import (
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
			reporter := newReporter(cmd, global)
			defer reporter.Close()
			return workflow.New(reporter).Deploy(cmd.Context(), global.ConfigPath, service, opts)
		},
	}

	cmd.Flags().BoolVar(&opts.Dirty, "dirty", false, "allow deploying a dirty git working tree")

	return cmd
}
