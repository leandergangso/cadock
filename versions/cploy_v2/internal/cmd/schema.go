package cmd

import (
	"fmt"

	"github.com/leander/cadock/internal/schema"
	"github.com/spf13/cobra"
)

var schemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Generate JSON Schema for deploy.yaml",
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := schema.Generate()
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	},
}

func init() { rootCmd.AddCommand(schemaCmd) }
