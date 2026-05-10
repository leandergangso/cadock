package cmd

import (
	"github.com/spf13/cobra"
)

func newSecretCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Manage your secrets",
	}

	cmd.AddCommand(
		newSecretListCmd(global),
		newSecretAddCmd(global),
	)

	return cmd
}

func newSecretListCmd(_ *globalFlags) *cobra.Command {
	var flags schemaFlags

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all secrets",
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO:
			return nil
		},
	}

	cmd.Flags().StringVar(&flags.Output, "output", ".cadock/schema.json", "schema output path")

	return cmd
}

func newSecretAddCmd(_ *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add new secret",
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO:
			return nil
		},
	}

	return cmd
}
