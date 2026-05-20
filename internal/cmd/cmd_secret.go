package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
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
		//newSecretsRotateCmd(global),
	)

	return cmd
}

func newSecretsListCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List encrypted secret keys",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			keys, err := secret.ListKeys(global.ConfigPath)
			if err != nil {
				return err
			}
			if len(keys) == 0 {
				ui.Info("No secrets found")
				return nil
			}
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
		Example: "cadock secret add REGISTRY_PASSWORD=supersecret",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value, ok := strings.Cut(args[0], "=")
			if !ok || strings.TrimSpace(key) == "" {
				return fmt.Errorf("expected key=value")
			}
			if err := secret.Set(global.ConfigPath, key, value); err != nil {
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

			err := secret.Remove(global.ConfigPath, key)
			if err != nil {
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
			err := secret.Edit(global.ConfigPath)
			if err != nil {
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
			err := secret.Rekey(global.ConfigPath)
			if err != nil {
				return err
			}
			ui.Success("Re-encrypted secrets")
			return nil
		},
	}
	return cmd
}
