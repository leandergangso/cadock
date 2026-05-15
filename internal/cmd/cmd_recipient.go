package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// NOTE: todo
// add comment to recipient keys
// auto rekey secrets when adding or removing through cli cmd

func newRecipientCmd(*globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipient",
		Short: "Manage recipients for encrypted secrets",
		RunE: func(cmd *cobra.Command, args []string) error {
			ui.Info(cmd, "not implemented")
			return nil
		},
	}

	cmd.AddCommand(
	//newRecipientListCmd(global),
	//newRecipientAddCmd(global),
	//newRecipientRemoveCmd(global),
	)

	return cmd
}

//func newRecipientListCmd(global *globalFlags) *cobra.Command {
//	cmd := &cobra.Command{
//		Use:   "list",
//		Short: "List all recipients",
//		Args:  cobra.NoArgs,
//		RunE: func(cmd *cobra.Command, args []string) error {
//			path := secret.RecipientsPath(global.ProjectDir)
//
//			recipients, err := secret.LoadRecipients(path)
//			if err != nil {
//				return err
//			}
//
//			for _, recipient := range recipients {
//				if recipient.Name == "" {
//					fmt.Fprintf(cmd.OutOrStdout(), "%s\n", recipient.PublicKey)
//					continue
//				}
//
//				fmt.Fprintf(cmd.OutOrStdout(), "%-24s %s\n", recipient.Name, recipient.PublicKey)
//			}
//
//			return nil
//		},
//	}
//
//	return cmd
//}
//
//func newRecipientAddCmd(global *globalFlags) *cobra.Command {
//	cmd := &cobra.Command{
//		Use:   "add <name> <public-key>",
//		Short: "Add a recipient",
//		Args:  cobra.ExactArgs(2),
//		RunE: func(cmd *cobra.Command, args []string) error {
//			name := args[0]
//			publicKey := args[1]
//
//			path := secret.RecipientsPath(global.ProjectDir)
//
//			return secret.AddRecipient(path, secret.Recipient{
//				Name:      name,
//				PublicKey: publicKey,
//			})
//		},
//	}
//
//	return cmd
//}
//
//func newRecipientRemoveCmd(global *globalFlags) *cobra.Command {
//	cmd := &cobra.Command{
//		Use:   "remove <name-or-public-key>",
//		Short: "Remove a recipient",
//		Aliases: []string{
//			"rm",
//			"delete",
//		},
//		Args: cobra.ExactArgs(1),
//		RunE: func(cmd *cobra.Command, args []string) error {
//			path := secret.RecipientsPath(global.ProjectDir)
//
//			return secret.RemoveRecipient(path, args[0])
//		},
//	}
//
//	return cmd
//}
