package cmd

import (
	"fmt"
	"github.com/leander/cadock/internal/bootstrap"
	"github.com/spf13/cobra"
)

var bootstrapCmd = &cobra.Command{Use: "bootstrap", Short: "Create local files or print VPS setup script"}
var bootstrapLocalCmd = &cobra.Command{Use: "local [project-name]", Short: "Create deploy.yaml and env examples", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
	project := "myproject"
	if len(args) == 1 {
		project = args[0]
	}
	return bootstrap.Local(project)
}}
var bootstrapVPSCmd = &cobra.Command{Use: "vps", Short: "Print VPS bootstrap script", RunE: func(cmd *cobra.Command, args []string) error { fmt.Print(bootstrap.VPS()); return nil }}

func init() {
	bootstrapCmd.AddCommand(bootstrapLocalCmd, bootstrapVPSCmd)
	rootCmd.AddCommand(bootstrapCmd)
}
