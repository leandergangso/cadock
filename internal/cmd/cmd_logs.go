package cmd

import (
	"os"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newLogsCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		server string
		tail   int
		follow bool
	}

	cmd := &cobra.Command{
		Use:   "logs <service>",
		Short: "Show service logs",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			reporter := ui.NewReporter(os.Stderr)
			defer reporter.Close()
			err = workflow.New(reporter).RunLogs(cmd.Context(), file, args[0], flags.server, flags.tail, flags.follow)
			if err != nil {
				return reporter.Failed(err)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&flags.server, "server", "", "limit logs to one server")
	cmd.Flags().IntVar(&flags.tail, "tail", 200, "number of log lines")
	cmd.Flags().BoolVarP(&flags.follow, "follow", "f", false, "follow logs")

	return cmd
}
