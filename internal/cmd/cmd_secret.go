package cmd

import (
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/spf13/cobra"

	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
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
			paths, err := config.ResolveSecretPaths(global.ConfigPath)
			if err != nil {
				return err
			}
			values, err := secret.ReadSecrets(paths.SecretsFile)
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
			paths, err := config.ResolveSecretPaths(global.ConfigPath)
			if err != nil {
				return err
			}
			if err := secret.Set(paths.SecretsFile, paths.RecipientsFile, key, value); err != nil {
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
			paths, err := config.ResolveSecretPaths(global.ConfigPath)
			if err != nil {
				return err
			}
			err = secret.Remove(paths.SecretsFile, paths.RecipientsFile, key)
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
			paths, err := config.ResolveSecretPaths(global.ConfigPath)
			if err != nil {
				return err
			}
			err = secret.Edit(paths.SecretsFile, paths.RecipientsFile)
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
			paths, err := config.ResolveSecretPaths(global.ConfigPath)
			if err != nil {
				return err
			}
			err = secret.Rekey(paths.SecretsFile, paths.RecipientsFile)
			if err != nil {
				return err
			}
			ui.Success("Re-encrypted secrets")
			return nil
		},
	}
	return cmd
}
