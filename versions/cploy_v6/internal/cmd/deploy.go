package cmd

import (
	"context"

	"github.com/leander/cadock/internal/engine"
	"github.com/spf13/cobra"
)

var deployTargetFlag string

var deployCmd = &cobra.Command{
	Use:   "deploy [target]",
	Short: "Deploy all services for a target",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target, _, err := resolveTarget(args, deployTargetFlag)
		if err != nil {
			return err
		}
		return engine.New(engine.Options{ConfigPath: configPath, TargetName: target, AgeIdentityPath: settings.AgeIdentityPath, DryRun: dryRun, Verbose: verbose, Logger: logger}).Deploy(context.Background())
	},
}

func init() {
	deployCmd.Flags().StringVarP(&deployTargetFlag, "target", "t", "", "Target to deploy; if omitted, an interactive picker is shown")
	rootCmd.AddCommand(deployCmd)
}
