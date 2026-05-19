package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newCaddyCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "caddy",
		Short: "Inspect remote Caddy",
	}
	cmd.AddCommand(
		newCaddyStatusCmd(global),
		newCaddyRoutesCmd(global),
	)
	return cmd
}

func newCaddyStatusCmd(global *globalFlags) *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check Caddy Admin API",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(newReporter(global)).CaddyStatus(cmd.Context(), file, server)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}

func newCaddyRoutesCmd(global *globalFlags) *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "routes",
		Short: "Show Caddy routes",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(newReporter(global)).CaddyRoutes(cmd.Context(), file, server)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}
