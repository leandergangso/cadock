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
		Use:   "list",
		Short: "List encrypted secret keys",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			secretFile := config.DefaultSecretsFile
			if global.ConfigPath != "" {
				file, err := config.Load(global.ConfigPath)
				if err != nil {
					return err
				}
				if file.Secrets != nil && file.Secrets.File != "" {
					secretFile = file.Secrets.File
				}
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
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value, ok := strings.Cut(args[0], "=")
			if !ok || strings.TrimSpace(key) == "" {
				return fmt.Errorf("expected key=value")
			}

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
		Use:   "remove <key>",
		Short: "Remove an encrypted secret",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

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
		Args:  exactArgs(0),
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
		Args:  exactArgs(0),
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

			if err := secret.Rekey(secretFile, recipientsFile); err != nil {
				return err
			}
			ui.Success("Re-encrypted secrets")
			return nil
		},
	}
	return cmd
}
