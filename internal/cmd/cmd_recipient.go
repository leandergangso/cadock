package cmd

import (
	"fmt"
	"os"

	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newRecipientCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipient",
		Short: "Manage recipients for encrypted secrets",
	}

	cmd.AddCommand(
		newRecipientListCmd(global),
		newRecipientAddCmd(global),
		newRecipientRemoveCmd(global),
		newRecipientCommentCmd(global),
	)

	return cmd
}

func newRecipientListCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List recipients",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := secret.ListRecipients(global.ConfigPath)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if entry.Comment == "" {
					fmt.Fprintln(os.Stdout, entry.Recipient)
					continue
				}
				fmt.Fprintf(os.Stdout, "%s\t%s\n", entry.Recipient, entry.Comment)
			}
			return nil
		},
	}
	return cmd
}

func newRecipientAddCmd(global *globalFlags) *cobra.Command {
	var comment string

	cmd := &cobra.Command{
		Use:   "add <recipient>",
		Short: "Add a recipient",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := secret.AddRecipient(global.ConfigPath, args[0], comment); err != nil {
				return err
			}
			if err := secret.Rekey(global.ConfigPath); err != nil {
				return err
			}
			ui.Success("Added recipient")
			return nil
		},
	}

	cmd.Flags().StringVar(&comment, "comment", "", "username, email, or note for this recipient")
	return cmd
}

func newRecipientRemoveCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <recipient>",
		Short: "Remove a recipient",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := secret.RemoveRecipient(global.ConfigPath, args[0]); err != nil {
				return err
			}
			if err := secret.Rekey(global.ConfigPath); err != nil {
				return err
			}
			ui.Success("Removed recipient")
			return nil
		},
	}
	return cmd
}

func newRecipientCommentCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment <recipient> <comment>",
		Short: "Set a recipient comment",
		Args:  exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := secret.SetRecipientComment(global.ConfigPath, args[0], args[1]); err != nil {
				return err
			}
			ui.Success("Updated recipient comment")
			return nil
		},
	}
	return cmd
}
