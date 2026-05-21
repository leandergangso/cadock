package cmd

import (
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
		Use:   "list",
		Short: "List recipients",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				if file.Secrets != nil && file.Secrets.Recipients != "" {
					recipientsFile = file.Secrets.Recipients
				}
			}
			entries, err := secret.ReadRecipientEntries(recipientsFile)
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
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			secretFile := config.DefaultSecretsFile
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				if file.Secrets != nil {
					if file.Secrets.File != "" {
						secretFile = file.Secrets.File
					}
					if file.Secrets.Recipients != "" {
						recipientsFile = file.Secrets.Recipients
					}
				}
			}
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
		Use:   "remove <recipient>",
		Short: "Remove a recipient",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			secretFile := config.DefaultSecretsFile
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				if file.Secrets != nil {
					if file.Secrets.File != "" {
						secretFile = file.Secrets.File
					}
					if file.Secrets.Recipients != "" {
						recipientsFile = file.Secrets.Recipients
					}
				}
			}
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
