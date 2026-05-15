package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newServerCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage servers",
	}

	cmd.AddCommand(
		newServerHardenCmd(global),
	)

	return cmd
}

func newServerHardenCmd(*globalFlags) *cobra.Command {
	//var opts workflow.ServerHardenOptions

	cmd := &cobra.Command{
		Use:   "harden <user@host>",
		Short: "Harden a server for production",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			//parts := strings.Split(args[0], "@")
			//if len(parts) != 2 {
			//	return fmt.Errorf("host misformed: %s", args[0])
			//}
			//user := parts[0]
			//host := parts[1]
			//reporter := newReporter(cmd, global)
			//defer reporter.Close()
			//err := workflow.New(reporter).RunServerHarden(cmd.Context(), user, host, opts)
			//if err != nil {
			//	return reporter.Failed(err)
			//}
			//reporter.Success("Server hardening completed")
			ui.Warn("not implemented")
			return nil
		},
	}

	//cmd.Flags().IntVar(&opts.Port, "port", 22, "ssh port to use")

	//cmd.Flags().BoolVar(&opts.SkipUpdate, "skip-update", false, "skip system update")
	//cmd.Flags().BoolVar(&opts.SkipFirewall, "skip-firewall", false, "skip firewall setup - ufw")
	//cmd.Flags().BoolVar(&opts.SkipFail2Ban, "skip-fail2ban", false, "skip fail2ban installation")
	//cmd.Flags().BoolVar(&opts.SkipDocker, "skip-docker", false, "skip docker installation")
	//cmd.Flags().BoolVar(&opts.SkipCaddy, "skip-caddy", false, "skip caddy installation")
	//cmd.Flags().BoolVar(&opts.SkipSSHD, "skip-sshd", false, "skip sshd configuration")

	return cmd
}
