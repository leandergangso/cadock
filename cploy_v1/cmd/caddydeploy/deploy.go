package caddydeploy

import (
	"fmt"

	"github.com/leander/caddydeploy/internal/config"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy <target>",
	Short: "Deploy a target",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return err
		}
		target, err := cfg.ResolveTarget(args[0])
		if err != nil {
			return err
		}

		// Placeholder: this is where the orchestrator will pull images, create blue/green containers,
		// healthcheck them, patch Caddy's Admin API, and stop old containers.
		fmt.Printf("deploy target=%s project=%s services=%d accessories=%d\n", args[0], cfg.Name, len(target.Services), len(target.Accessories))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deployCmd)
}
