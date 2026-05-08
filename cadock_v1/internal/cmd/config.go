package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/spf13/cobra"
)

func newConfigCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Validate, render, and generate schema",
	}

	cmd.AddCommand(newConfigRenderCommand(app))
	cmd.AddCommand(newConfigValidateCommand(app))
	cmd.AddCommand(newConfigSchemaCommand(app))

	return cmd
}

func newConfigRenderCommand(app *App) *cobra.Command {
	var jsonOut bool

	cmd := &cobra.Command{
		Use:   "render",
		Short: "Render resolved config",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := loadDeployFile(app)
			if err != nil {
				return err
			}

			if jsonOut {
				data, err := json.MarshalIndent(file, "", "  ")
				if err != nil {
					return err
				}

				fmt.Println(string(data))
				return nil
			}

			data, err := json.MarshalIndent(file, "", "  ")
			if err != nil {
				return err
			}

			fmt.Println(string(data))
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOut, "json", false, "render JSON")
	return cmd
}

func newConfigValidateCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate deploy file",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := loadDeployFile(app)
			if err != nil {
				return err
			}

			fmt.Println("valid")
			return nil
		},
	}

	return cmd
}

func newConfigSchemaCommand(app *App) *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Generate JSON schema",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := deploy.Schema()
			if err != nil {
				return err
			}

			if output == "" {
				fmt.Println(string(data))
				return nil
			}

			return os.WriteFile(output, data, 0o644)
		},
	}

	cmd.Flags().StringVar(&output, "output", "", "output path")
	return cmd
}
