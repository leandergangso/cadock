package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newConfigCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Validate, render, and generate schema for deploy.yaml",
	}

	cmd.AddCommand(
		newConfigSchemaCmd(global),
		newConfigValidateCmd(global),
	)

	return cmd
}

func newConfigSchemaCmd(*globalFlags) *cobra.Command {
	var flags struct {
		Output string
	}

	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Generate JSON Schema for deploy.yaml",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			err := config.WriteJSONSchema(flags.Output)
			if err != nil {
				return err
			}
			ui.Success("Generated JSON Schema: %s", flags.Output)
			return nil
		},
	}

	cmd.Flags().StringVar(&flags.Output, "output", config.DefaultSchemaPath, "schema output path")

	return cmd
}

func newConfigValidateCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate deploy.yaml",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			ui.Success("Deploy file is valid: %s", global.ConfigPath)
			return nil
		},
	}

	return cmd
}
