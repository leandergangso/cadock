package cmd

import (
	"github.com/spf13/cobra"
)

func newRecipientCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipient",
		Short: "Manage recipients for encrypted secrets",
	}

	cmd.AddCommand(
	//newRecipientListCmd(global),
	//newRecipientEditCmd(global),
	//newRecipientAddCmd(global),
	//newRecipientRemoveCmd(global),
	)

	return cmd
}
