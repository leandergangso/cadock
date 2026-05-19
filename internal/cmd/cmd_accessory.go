package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newAccessoryCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "accessory",
		Short: "Manage accessories",
	}
	cmd.AddCommand(
		newAccessoryStatusCmd(global),
		newAccessoryLogsCmd(global),
		newAccessoryStartCmd(global),
		newAccessoryStopCmd(global),
		newAccessoryRestartCmd(global),
		newAccessoryRemoveCmd(global),
	)
	return cmd
}

func newAccessoryStatusCmd(global *globalFlags) *cobra.Command {
	var server string
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "status [name]",
		Short: "Show accessory status",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			statuses, err := workflow.New(newReporter(global)).AccessoryStatus(cmd.Context(), file, name, server)
			if err != nil {
				return err
			}
			if asJSON {
				encoder := json.NewEncoder(os.Stdout)
				encoder.SetIndent("", "  ")
				return encoder.Encode(statuses)
			}
			for _, status := range statuses {
				ports := strings.Join(status.HostPorts, ",")
				if ports == "" {
					ports = "-"
				}
				fmt.Fprintf(os.Stdout, "%s\t%s\t%s\t%s\t%s\n", status.Accessory, status.Server, status.State, status.Container, ports)
			}
			if len(statuses) == 0 {
				ui.Info("No managed accessories found")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "limit status to one server")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

func newAccessoryLogsCmd(global *globalFlags) *cobra.Command {
	var server string
	var tail int
	var follow bool

	cmd := &cobra.Command{
		Use:   "logs <name>",
		Short: "Show accessory logs",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			reporter := newReporter(global)
			defer reporter.Close()
			reporter.Start("Streaming accessory logs")
			err = workflow.New(reporter).RunAccessoryLogs(cmd.Context(), file, args[0], server, tail, follow)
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

func newAccessoryStartCmd(global *globalFlags) *cobra.Command {
	var server string

	cmd := &cobra.Command{
		Use:   "start <name>",
		Short: "Start accessory",
		Args:  exactArgs(1),
		RunE: reportedRun(global, "Start accessory", "Start completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunAccessoryStart(cmd.Context(), file, args[0], server)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}

func newAccessoryStopCmd(global *globalFlags) *cobra.Command {
	var server string

	cmd := &cobra.Command{
		Use:   "stop <name>",
		Short: "Stop accessory",
		Args:  exactArgs(1),
		RunE: reportedRun(global, "Stop accessory", "Stop completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunAccessoryStop(cmd.Context(), file, args[0], server)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}

func newAccessoryRestartCmd(global *globalFlags) *cobra.Command {
	var server string

	cmd := &cobra.Command{
		Use:   "restart <name>",
		Short: "Restart accessory",
		Args:  exactArgs(1),
		RunE: reportedRun(global, "Restart accessory", "Restart completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunAccessoryRestart(cmd.Context(), file, args[0], server)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}

func newAccessoryRemoveCmd(global *globalFlags) *cobra.Command {
	var server string
	var volumes bool

	cmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove accessory",
		Args:  exactArgs(1),
		RunE: reportedRun(global, "Remove accessory", "Remove completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunAccessoryRemove(cmd.Context(), file, args[0], server, volumes)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	cmd.Flags().BoolVar(&volumes, "volumes", false, "remove anonymous volumes")
	return cmd
}
