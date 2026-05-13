package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newBootstrapCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Prepare hosts for Cadock deployments",
	}

	cmd.AddCommand(
		newBootstrapDeployCmd(global),
		newBootstrapVPSCmd(global),
	)

	return cmd
}

func newBootstrapDeployCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Prepare existing hosts for Cadock deployments",
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := newReporter(cmd, global)
			defer reporter.Close()
			return workflow.New(reporter).BootstrapDeploy(cmd.Context(), global.ConfigPath)
		},
	}
	return cmd
}

func newBootstrapVPSCmd(global *globalFlags) *cobra.Command {
	var opts workflow.BootstrapVPSOptions

	cmd := &cobra.Command{
		Use:   "vps <user@host>",
		Short: "Harden a VPS for production use",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := ui.NewReporter(cmd.ErrOrStderr(), ui.ReporterOptions{
				Verbose: global.Verbose,
				NoColor: global.NoColor,
			})
			defer reporter.Close()
			host := args[0]
			return workflow.New(reporter).BootstrapVPS(cmd.Context(), host, opts)
		},
	}

	cmd.Flags().IntVar(&opts.Port, "port", 22, "ssh port to use")

	cmd.Flags().BoolVar(&opts.SkipUpdate, "skip-update", false, "skip system update")
	cmd.Flags().BoolVar(&opts.SkipFirewall, "skip-firewall", false, "skip firewall setup - ufw")
	cmd.Flags().BoolVar(&opts.SkipFail2Ban, "skip-fail2ban", false, "skip fail2ban installation")
	cmd.Flags().BoolVar(&opts.SkipDocker, "skip-docker", false, "skip docker installation")
	cmd.Flags().BoolVar(&opts.SkipCaddy, "skip-caddy", false, "skip caddy installation")
	cmd.Flags().BoolVar(&opts.SkipSSHD, "skip-sshd", false, "skip sshd configuration")

	return cmd
}
