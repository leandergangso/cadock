package cmd

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/config"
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
	)

	return cmd
}

func newRecipientListCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List recipients",
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("expected no arguments, got %d", len(args))
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			entries, err := secret.ReadRecipientEntries(file.Secrets.Recipients)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if entry.Comment == "" {
					ui.Line("%s", entry.Recipient)
					continue
				}
				ui.Line("%s # %s", entry.Recipient, entry.Comment)
			}
			return nil
		},
	}
	return cmd
}

func newRecipientAddCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <recipient>",
		Short: "Add a recipient",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("expected 1 argument, got %d", len(args))
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			secretFile := file.Secrets.File
			recipientsFile := file.Secrets.Recipients
			if err := secret.AddRecipient(recipientsFile, args[0]); err != nil {
				return err
			}
			if err := secret.Rekey(secretFile, recipientsFile); err != nil {
				return err
			}
			ui.Success("Added recipient")
			return nil
		},
	}
	return cmd
}

func newRecipientRemoveCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "remove <recipient>",
		Short:   "Remove a recipient",
		Aliases: []string{"rm"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("expected 1 argument, got %d", len(args))
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			secretFile := file.Secrets.File
			recipientsFile := file.Secrets.Recipients
			if err := secret.RemoveRecipient(recipientsFile, args[0]); err != nil {
				return err
			}
			if err := secret.Rekey(secretFile, recipientsFile); err != nil {
				return err
			}
			ui.Success("Removed recipient")
			return nil
		},
	}
	return cmd
}
