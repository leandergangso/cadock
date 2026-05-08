package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// TODO:
// use scoped vars instead of struct for flags.
// have DeployOptions struct or something in engine for easier arugment handling

// DeployFlags contains flags for the deploy command.
type DeployFlags struct {
	Service         string
	Tag             string
	Dirty           bool
	NoBuild         bool
	NoPush          bool
	Host            string
	Group           string
	SkipHealthcheck bool
}

// newDeployCmd creates the deploy command.
func newDeployCmd(global *GlobalFlags) *cobra.Command {
	var flags DeployFlags

	command := &cobra.Command{
		Use:   "deploy [service]",
		Short: "Build, push, and deploy services",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				flags.Service = args[0]
			}

			reporter := ui.NewPlanReporter(
				ui.WithOutput(cmd.OutOrStdout()),
				ui.WithErrorOutput(cmd.ErrOrStderr()),
				ui.WithVerbose(global.Verbose),
				ui.WithNoColor(global.NoColor),
			)

			return engine.Deploy(
				cmd.Context(),
				global.File,
				flags.Service,
				flags.Tag,
				flags.Dirty,
				flags.NoBuild,
				flags.NoPush,
				flags.Host,
				flags.Group,
				flags.SkipHealthcheck,
				global.Verbose,
				reporter,
			)
		},
	}

	command.Flags().StringVar(&flags.Service, "service", "", "service to deploy")
	command.Flags().StringVar(&flags.Tag, "tag", "", "image tag override")
	command.Flags().BoolVar(&flags.Dirty, "dirty", false, "allow deploying a dirty git working tree")
	command.Flags().BoolVar(&flags.NoBuild, "no-build", false, "skip local image build")
	command.Flags().BoolVar(&flags.NoPush, "no-push", false, "skip image push and deploy existing registry image")
	command.Flags().StringVar(&flags.Host, "host", "", "limit to one SSH host")
	command.Flags().StringVar(&flags.Group, "group", "", "limit to one server group")
	command.Flags().BoolVar(&flags.SkipHealthcheck, "skip-healthcheck", false, "skip service healthchecks")

	return command
}
