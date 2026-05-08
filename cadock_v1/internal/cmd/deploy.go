package cmd

import (
	"context"

	"github.com/leandergangso/cadock/internal/engine"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/spf13/cobra"
)

func newDeployCommand(app *App) *cobra.Command {
	var tag string
	var dirty bool
	var noBuild bool
	var noPush bool
	var host string
	var group string
	var skipHealthcheck bool

	cmd := &cobra.Command{
		Use:   "deploy [service]",
		Short: "Build, push, and deploy services",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := loadDeployFile(app)
			if err != nil {
				return err
			}

			secrets, err := loadSecrets(file)
			if err != nil {
				return err
			}

			registryPass, err := secret.ResolveSecretRef(file.Registry.Password, secrets)
			if err != nil {
				return err
			}

			service := ""
			if len(args) > 0 {
				service = args[0]
			}

			input := engine.DeployInput{
				File:            file,
				DeployFilePath:  app.File,
				Service:         service,
				Tag:             tag,
				Dirty:           dirty,
				NoBuild:         noBuild,
				NoPush:          noPush,
				SkipHealthcheck: skipHealthcheck,
				Host:            host,
				Group:           group,
				Secrets:         secrets,
				RegistryPass:    registryPass,
			}

			eng := loadEngine(app)
			plan, err := eng.DeployPlan(context.Background(), input)
			if err != nil {
				return err
			}

			return runPlan(context.Background(), app, plan)
		},
	}

	cmd.Flags().StringVar(&tag, "tag", "", "image tag override")
	cmd.Flags().BoolVar(&dirty, "dirty", false, "allow deploying a dirty git working tree")
	cmd.Flags().BoolVar(&noBuild, "no-build", false, "skip local Docker build")
	cmd.Flags().BoolVar(&noPush, "no-push", false, "skip push and deploy an existing registry image")
	cmd.Flags().StringVar(&host, "host", "", "deploy one SSH host")
	cmd.Flags().StringVar(&group, "group", "", "deploy one server group")
	cmd.Flags().BoolVar(&skipHealthcheck, "skip-healthcheck", false, "skip container healthcheck")

	return cmd
}
