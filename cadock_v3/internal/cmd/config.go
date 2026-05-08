package cmd

import (
	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// SchemaFlags contains flags for config schema.
type SchemaFlags struct {
	Output string
}

// newConfigCmd creates the config command group.
func newConfigCmd(global *GlobalFlags) *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Validate, render, and generate schema for deploy.yaml",
	}

	command.AddCommand(newConfigSchemaCmd(global))
	command.AddCommand(newConfigValidateCmd(global))

	return command
}

// newConfigSchemaCmd creates the JSON Schema generation command.
func newConfigSchemaCmd(global *GlobalFlags) *cobra.Command {
	flags := &SchemaFlags{Output: ".cadock/schema.json"}

	command := &cobra.Command{
		Use:   "schema",
		Short: "Generate JSON Schema for deploy.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			err := deploy.WriteJSONSchema(flags.Output)
			if err != nil {
				return err
			}

			return ui.Success(cmd, "Generated JSON Schema: %s", flags.Output)
		},
	}

	command.Flags().StringVar(&flags.Output, "output", flags.Output, "schema output path")

	return command
}

// newConfigValidateCmd creates the deploy file validation command.
func newConfigValidateCmd(global *GlobalFlags) *cobra.Command {
	command := &cobra.Command{
		Use:   "validate",
		Short: "Validate deploy.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := deploy.Load(global.File)
			if err != nil {
				return err
			}

			return ui.Success(cmd, "Deploy file is valid: %s", global.File)
		},
	}

	return command
}
