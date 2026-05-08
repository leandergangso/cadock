package cmd

import (
	"fmt"

	"github.com/leander/cadock/internal/deploy"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy <target>",
	Short: "Deploy services for a target",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		file, err := deploy.Load(configPath)
		if err != nil {
			return err
		}
		target, err := file.Target(args[0])
		if err != nil {
			return err
		}
		// Orchestration will live behind this command:
		// pull image -> start inactive container -> healthcheck -> patch Caddy Admin API -> drain old container.
		fmt.Printf("deploy target=%s project=%s services=%d accessories=%d\n", args[0], file.Name, len(target.Services), len(target.Accessories))
		return nil
	},
}

func init() { rootCmd.AddCommand(deployCmd) }
