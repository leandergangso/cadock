package cmd

import (
	"fmt"
	"github.com/leander/cadock/internal/schema"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(schemaCmd)
}

var schemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Generate deploy.yaml JSON Schema",
	RunE: func(cmd *cobra.Command, args []string) error {
		b, err := schema.Generate()
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	},
}
