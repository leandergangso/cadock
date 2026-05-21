package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newHardenCmd(*globalFlags) *cobra.Command {
	var flags struct {
		sshPort  int
		timezone string
		yes      bool
	}

	cmd := &cobra.Command{
		Use:   "harden <ssh-target>",
		Short: "Apply a VPS hardening baseline",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := ui.NewReporter()
			defer reporter.Close()
			return workflow.New(reporter).RunHarden(cmd.Context(), args[0], flags.sshPort, flags.timezone, flags.yes)
		},
	}

	cmd.Flags().IntVar(&flags.sshPort, "ssh-port", 22, "SSH port for the target host")
	cmd.Flags().StringVar(&flags.timezone, "timezone", "UTC", "timezone to set on the server")
	cmd.Flags().BoolVar(&flags.yes, "yes", false, "skip the hardening confirmation prompt")

	return cmd
}
