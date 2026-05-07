package cmd

import (
	"fmt"
	"github.com/leandergangso/cploy/internal/schema"
	"github.com/spf13/cobra"
)

var schemaCmd = &cobra.Command{Use: "schema", Short: "Generate deploy.yaml JSON Schema", RunE: func(cmd *cobra.Command, args []string) error {
	b, err := schema.Generate()
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}}

func init() { rootCmd.AddCommand(schemaCmd) }
