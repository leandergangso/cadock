package cmd

import "github.com/spf13/cobra"

func newServiceCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "service",
		Short: "Manage services",
	}

	cmd.AddCommand(
		newStatusCmd(global),
		newLogsCmd(global),
		newStartCmd(global),
		newStopCmd(global),
		newRestartCmd(global),
		newRemoveCmd(global),
		newRollbackCmd(global),
	)

	return cmd
}
