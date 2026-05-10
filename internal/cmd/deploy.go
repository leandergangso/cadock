package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// TODO:
// use scoped vars instead of struct for flags.
// have DeployOptions struct or something in engine for easier arugment handling

func newDeployCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		Service string
		//Tag             string
		Dirty bool
		//NoBuild         bool
		//NoPush          bool
		//Host            string
		//Group           string
		//SkipHealthcheck bool
	}

	cmd := &cobra.Command{
		Use:   "deploy [service]",
		Short: "Build, push, and deploy services",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				flags.Service = args[0]
			}
			reporter := ui.NewReporter(cmd.ErrOrStderr(), ui.ReporterOptions{
				Verbose: global.Verbose,
				NoColor: global.NoColor,
			})
			defer reporter.Close()
			return engine.Deploy(cmd.Context(), reporter, global.ConfigFile, flags.Dirty, flags.Service)
		},
	}

	cmd.Flags().StringVar(&flags.Service, "service", "", "service to deploy")
	cmd.Flags().BoolVar(&flags.Dirty, "dirty", false, "allow deploying a dirty git working tree")
	//cmd.Flags().StringVar(&flags.Tag, "tag", "", "image tag override")
	//cmd.Flags().BoolVar(&flags.NoBuild, "no-build", false, "skip local image build")
	//cmd.Flags().BoolVar(&flags.NoPush, "no-push", false, "skip image push and deploy existing registry image")
	//cmd.Flags().StringVar(&flags.Host, "host", "", "limit to one SSH host")
	//cmd.Flags().StringVar(&flags.Group, "group", "", "limit to one server group")
	//cmd.Flags().BoolVar(&flags.SkipHealthcheck, "skip-healthcheck", false, "skip service healthchecks")

	return cmd
}
