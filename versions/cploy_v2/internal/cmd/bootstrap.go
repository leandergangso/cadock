package cmd

import (
	"fmt"

	"github.com/leander/cadock/internal/bootstrap"
	"github.com/spf13/cobra"
)

var bootstrapCmd = &cobra.Command{Use: "bootstrap", Short: "Create local project files or print VPS setup script"}

var bootstrapLocalCmd = &cobra.Command{
	Use:   "local [project-name]",
	Short: "Create deploy.yaml and example env files in the current directory",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project := "myproject"
		if len(args) == 1 {
			project = args[0]
		}
		return bootstrap.Local(project)
	},
}

var bootstrapVPSCmd = &cobra.Command{
	Use:   "vps",
	Short: "Print a VPS bootstrap script for Docker and caddy-api",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print(bootstrap.VPS())
		return nil
	},
}

func init() {
	bootstrapCmd.AddCommand(bootstrapLocalCmd, bootstrapVPSCmd)
	rootCmd.AddCommand(bootstrapCmd)
}
