package cmd

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newLogsCommand(app *App) *cobra.Command {
	var serviceFlag string
	var host string
	var group string
	var tail int
	var follow bool

	cmd := &cobra.Command{
		Use:   "logs [service]",
		Short: "Show service logs",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := loadDeployFile(app)
			if err != nil {
				return err
			}

			service := serviceFlag
			if service == "" && len(args) > 0 {
				service = args[0]
			}

			if service == "" {
				return fmt.Errorf("service is required")
			}

			eng := loadEngine(app)
			return eng.Logs(context.Background(), engine.LogsInput{
				File:    file,
				Service: service,
				Host:    host,
				Group:   group,
				Tail:    tail,
				Follow:  follow,
			})
		},
	}

	cmd.Flags().StringVar(&serviceFlag, "service", "", "service name")
	cmd.Flags().StringVar(&host, "host", "", "one SSH host")
	cmd.Flags().StringVar(&group, "group", "", "one server group")
	cmd.Flags().IntVar(&tail, "tail", 100, "number of lines")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "follow logs")

	return cmd
}
