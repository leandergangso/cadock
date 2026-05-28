package cmd

import (
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
	"slices"
)

func newSecretCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Manage encrypted secrets",
	}

	cmd.AddCommand(
		newSecretsListCmd(global),
		newSecretsAddCmd(global),
		newSecretsRemoveCmd(global),
		newSecretsEditCmd(global),
		newSecretsRekeyCmd(global),
	)

	return cmd
}

func newSecretsListCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List encrypted secret keys",
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("expected no arguments, got %d", len(args))
			}
			secretFile := config.DefaultSecretsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				secretFile = file.Secrets.File
			}
			values, err := secret.ReadSecrets(secretFile)
			if err != nil {
				return err
			}
			keys := make([]string, 0, len(values))
			for key := range values {
				keys = append(keys, key)
			}
			if len(keys) == 0 {
				ui.Info("No secrets found")
				return nil
			}
			slices.Sort(keys)
			for _, key := range keys {
				ui.Line(key)
			}
			return nil
		},
	}
	return cmd
}

func newSecretsAddCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "add",
		Short:   "Add or update an encrypted secret",
		Example: "cadock secret add REGISTRY_TOKEN=supersecret",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("expected 1 argument, got %d", len(args))
			}
			key, value, ok := strings.Cut(args[0], "=")
			key = strings.TrimSpace(key)
			if !ok || key == "" {
				return fmt.Errorf("expected key=value")
			}

			secretFile := config.DefaultSecretsFile
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				secretFile = file.Secrets.File
				recipientsFile = file.Secrets.Recipients
			}

			if err := secret.Set(secretFile, recipientsFile, key, value); err != nil {
				return err
			}
			ui.Success("Saved secret: %s", key)
			return nil
		},
	}
	return cmd
}

func newSecretsRemoveCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "remove <key>",
		Short:   "Remove an encrypted secret",
		Aliases: []string{"rm"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("expected 1 argument, got %d", len(args))
			}
			key := args[0]

			secretFile := config.DefaultSecretsFile
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				secretFile = file.Secrets.File
				recipientsFile = file.Secrets.Recipients
			}

			if err := secret.Remove(secretFile, recipientsFile, key); err != nil {
				return err
			}
			ui.Success("Removed secret: %s", key)
			return nil
		},
	}
	return cmd
}

func newSecretsEditCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit encrypted secrets in $EDITOR",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("expected no arguments, got %d", len(args))
			}
			secretFile := config.DefaultSecretsFile
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				secretFile = file.Secrets.File
				recipientsFile = file.Secrets.Recipients
			}

			if err := secret.Edit(secretFile, recipientsFile); err != nil {
				return err
			}
			ui.Success("Updated encrypted secrets")
			return nil
		},
	}
	return cmd
}

func newSecretsRekeyCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rekey",
		Short: "Re-encrypt secrets with the current recipients",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("expected no arguments, got %d", len(args))
			}
			secretFile := config.DefaultSecretsFile
			recipientsFile := config.DefaultRecipientsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				secretFile = file.Secrets.File
				recipientsFile = file.Secrets.Recipients
			}

			if err := secret.Rekey(secretFile, recipientsFile); err != nil {
				return err
			}
			ui.Success("Re-encrypted secrets")
			return nil
		},
	}
	return cmd
}
