package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newVpsCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vps",
		Short: "Manage VPS",
	}

	cmd.AddCommand(
		newVpsHardenCmd(global),
	)

	return cmd
}

func newVpsHardenCmd(global *globalFlags) *cobra.Command {
	var opts workflow.VpsHardenOptions

	cmd := &cobra.Command{
		Use:   "harden <user@host>",
		Short: "Harden a VPS for production",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			host := args[0]
			reporter := newReporter(cmd, global)
			defer reporter.Close()
			return workflow.New(reporter).VpsHarden(cmd.Context(), host, opts)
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
