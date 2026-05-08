package cmd

import (
	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newConfigCommand(global *GlobalFlags) *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Validate, render, and generate schema for deploy.yaml",
	}

	command.AddCommand(newConfigValidateCommand(global))
	command.AddCommand(newConfigSchemaCommand(global))

	return command
}

func newConfigValidateCommand(global *GlobalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate deploy.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := deploy.Load(global.File)
			if err != nil {
				return err
			}

			return file.Validate()
		},
	}
}

func newConfigSchemaCommand(_ *GlobalFlags) *cobra.Command {
	var output string

	command := &cobra.Command{
		Use:   "schema",
		Short: "Generate JSON Schema for deploy.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			err := deploy.WriteJSONSchema(output)
			if err != nil {
				return err
			}
			return ui.Success(cmd, "Generated JSON Schema: %s\n", output)
		},
	}

	command.Flags().StringVar(&output, "output", ".cadock/schema.json", "schema output path")

	return command
}
