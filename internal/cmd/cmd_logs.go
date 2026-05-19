package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newLogsCmd(global *globalFlags) *cobra.Command {
	var server string
	var tail int
	var follow bool

	cmd := &cobra.Command{
		Use:   "logs <service>",
		Short: "Show service logs",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			reporter := newReporter(global)
			defer reporter.Close()
			reporter.Start("Streaming logs")
			err = workflow.New(reporter).RunLogs(cmd.Context(), file, args[0], server, tail, follow)
			if err != nil {
				return reporter.Failed(err)
			}
			reporter.Success("Logs completed")
			return nil
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "limit logs to one server")
	cmd.Flags().IntVar(&tail, "tail", 200, "number of log lines")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "follow logs")

	return cmd
}
