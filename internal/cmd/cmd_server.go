package cmd

import (
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newServerCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage servers",
	}

	cmd.AddCommand(newServerHardenCmd(global))

	return cmd
}

func newServerHardenCmd(global *globalFlags) *cobra.Command {
	var opts workflow.ServerHardenOptions

	cmd := &cobra.Command{
		Use:   "harden <user@host>",
		Short: "Harden a server for production",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			user, host, ok := strings.Cut(strings.TrimSpace(args[0]), "@")
			if !ok || user == "" || host == "" {
				return fmt.Errorf("expected user@host")
			}

			reporter := newReporter(global)
			defer reporter.Close()
			reporter.Start("Hardening server")
			err := workflow.New(reporter).RunServerHarden(cmd.Context(), user, host, opts)
			if err != nil {
				return reporter.Failed(err)
			}
			reporter.Success("Server hardening completed")
			return nil
		},
	}

	cmd.Flags().IntVar(&opts.Port, "port", 22, "ssh port to use")
	cmd.Flags().BoolVar(&opts.SkipUpdate, "skip-update", false, "skip system update")
	cmd.Flags().BoolVar(&opts.SkipFirewall, "skip-firewall", false, "skip firewall setup")
	cmd.Flags().BoolVar(&opts.SkipFail2Ban, "skip-fail2ban", false, "skip fail2ban installation")
	cmd.Flags().BoolVar(&opts.SkipDocker, "skip-docker", false, "skip docker installation")
	cmd.Flags().BoolVar(&opts.SkipCaddy, "skip-caddy", false, "skip caddy installation")
	cmd.Flags().BoolVar(&opts.SkipSSHD, "skip-sshd", false, "skip sshd configuration")

	return cmd
}
