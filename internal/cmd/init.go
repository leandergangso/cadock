package cmd

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/bootstrap"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:           "init <name>",
	Short:         "Initialize cadock for your project",
	Args:          cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("missing required <name> argument")
		}
		projectName := args[0]
		return bootstrap.Local(projectName)
	},
}
