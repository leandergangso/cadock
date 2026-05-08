package cmd

import (
	"context"
	"github.com/leander/cadock/internal/engine"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy <target>",
	Short: "Deploy all services for a target",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return engine.New(engine.Options{
			ConfigPath:      configPath,
			TargetName:      args[0],
			AgeIdentityPath: settings.AgeIdentityPath,
			DryRun:          dryRun,
		}).Deploy(context.Background())
	},
}

func init() { rootCmd.AddCommand(deployCmd) }
