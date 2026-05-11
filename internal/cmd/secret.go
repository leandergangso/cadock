package cmd

import (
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
		RunE: func(cmd *cobra.Command, args []string) error {
			keys, err := secret.ListKeys(global.ConfigPath)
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
	cmd := &cobra.Command{
		Use:   "add <key> <value>",
		Short: "Add or update an encrypted secret",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 2 {
				ui.Warn(cmd, "missing required arguments")
				return cmd.Usage()
			}
			key := args[0]
			val := args[1]

			err := secret.Set(global.ConfigPath, key, val)
			if err != nil {
				return err
			}

			ui.Success(cmd, "Saved secret: %s", key)
			return nil
		},
	}

	return cmd
}

func newSecretsRemoveCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <key>",
		Short: "Add or update an encrypted secret",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				ui.Warn(cmd, "missing required argument")
				return cmd.Usage()
			}
			key := args[0]

			err := secret.Remove(global.ConfigPath, key)
			if err != nil {
				return err
			}

			ui.Success(cmd, "Removed secret: %s", key)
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
			err := secret.Edit(global.ConfigPath)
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
			err := secret.Rekey(global.ConfigPath)
			if err != nil {
				return err
			}
			ui.Success(cmd, "Re-encrypted secrets")
			return nil
		},
	}
	return cmd
}
