package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

func newSecretCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Manage encrypted deploy secrets",
	}

	cmd.AddCommand(
		newSecretsListCmd(global),
		newSecretsAddCmd(global),
		newSecretsEditCmd(global),
		newSecretsRekeyCmd(global),
	)

	return cmd
}

func newSecretsListCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List encrypted secret keys",
		RunE: func(cmd *cobra.Command, args []string) error {
			keys, err := secret.ListKeys(global.ConfigFile)
			if err != nil {
				return err
			}
			if len(keys) == 0 {
				ui.Info(cmd, "No secrets found")
				return nil
			}
			for _, key := range keys {
				ui.Line(cmd, key)
			}
			return nil
		},
	}

	return cmd
}

func newSecretsAddCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		Value string
	}

	cmd := &cobra.Command{
		Use:   "add <key>",
		Short: "Add or update an encrypted secret",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			if flags.Value == "" {
				return fmt.Errorf("--value is required")
			}

			err := secret.Set(global.ConfigFile, key, flags.Value)
			if err != nil {
				return err
			}

			ui.Success(cmd, "Saved secret: %s", key)
			return nil
		},
	}

	cmd.Flags().StringVar(&flags.Value, "value", "", "Secret value")

	return cmd
}

func newSecretsEditCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit encrypted secrets in $EDITOR",
		RunE: func(cmd *cobra.Command, args []string) error {
			err := secret.Edit(global.ConfigFile)
			if err != nil {
				return err
			}
			ui.Success(cmd, "Updated encrypted secrets")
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
			err := secret.Rekey(global.ConfigFile)
			if err != nil {
				return err
			}
			ui.Success(cmd, "Re-encrypted secrets")
			return nil
		},
	}
	return cmd
}
