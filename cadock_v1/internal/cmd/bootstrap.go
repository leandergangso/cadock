package cmd

import (
	"context"

	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newBootstrapCommand(app *App) *cobra.Command {
	var host string
	var group string
	var caddyMode string

	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Prepare VPS hosts for deployment",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := loadDeployFile(app)
			if err != nil {
				return err
			}

			eng := loadEngine(app)
			plans, err := eng.BootstrapPlans(context.Background(), engine.BootstrapInput{
				File:  file,
				Host:  host,
				Group: group,
				Caddy: caddyMode,
			})
			if err != nil {
				return err
			}

			return runPlans(context.Background(), app, plans)
		},
	}

	cmd.Flags().StringVar(&host, "host", "", "bootstrap one SSH host")
	cmd.Flags().StringVar(&group, "group", "", "bootstrap one server group")
	cmd.Flags().StringVar(&caddyMode, "caddy", "auto", "install Caddy: auto, true, or false")

	return cmd
}
