package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newDeployCommand(global *GlobalFlags) *cobra.Command {
	flags := &engine.DeployFlags{}

	command := &cobra.Command{
		Use:   "deploy [service]",
		Short: "Build, push, and deploy services",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flags.File = global.File
			if len(args) == 1 {
				flags.Service = args[0]
			}

			eng := engine.New(newReporter(global))
			return eng.Deploy(cmd.Context(), *flags)
		},
	}

	command.Flags().StringVar(&flags.Service, "service", "", "service to deploy")
	command.Flags().StringVar(&flags.Tag, "tag", "", "image tag to deploy")
	command.Flags().BoolVar(&flags.Dirty, "dirty", false, "allow deploying a dirty git working tree")
	command.Flags().BoolVar(&flags.NoBuild, "no-build", false, "skip local image build")
	command.Flags().BoolVar(&flags.NoPush, "no-push", false, "skip image push and deploy existing registry image")
	command.Flags().StringVar(&flags.Host, "host", "", "only deploy to a specific SSH host")
	command.Flags().StringVar(&flags.Group, "group", "", "only deploy to a specific server group")
	command.Flags().BoolVar(&flags.SkipHealthcheck, "skip-healthcheck", false, "skip service healthcheck")

	return command
}
