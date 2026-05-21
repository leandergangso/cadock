package cmd

import (
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newRollbackCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rollback <service> <tag>",
		Short: "Deploy an existing registry image tag for one service",
		Args:  exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			tag := strings.TrimSpace(args[1])
			if tag == "" {
				return argumentError(cmd, args[:1], 2, 2)
			}

			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			reporter := ui.NewReporter()
			defer reporter.Close()

			err = workflow.New(reporter).RunDeploy(cmd.Context(), file, global.ConfigPath, args[0], workflow.DeployOptions{
				ImageTag: tag,
			})
			if err != nil {
				return reporter.Failed(err)
			}
			return nil
		},
	}

	return cmd
}
