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
		newRecipientInitCmd(global),
		newRecipientListCmd(global),
		newRecipientAddCmd(global),
		newRecipientRemoveCmd(global),
	)

	return cmd
}

func newRecipientInitCmd(_ *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize local identity",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := secret.EnsureIdentity()
			if err != nil {
				return err
			}

			if res.Created {
				ui.Success("Created identity file: %s", res.Path)
			} else {
				ui.Info("Identity file already exists at: %s", res.Path)
				ui.Info("Public key: %s", res.RecipientKey)
			}

			return nil
		},
	}
	return cmd
}

func newRecipientListCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List recipients",
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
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
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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
