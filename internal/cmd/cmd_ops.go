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

func newStatusCmd(global *globalFlags) *cobra.Command {
	var server string
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "status [service]",
		Short: "Show service container status",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			service := ""
			if len(args) == 1 {
				service = args[0]
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			statuses, err := workflow.New(newReporter(global)).Status(cmd.Context(), file, service, server)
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
				upstream := status.Upstream
				if upstream == "" {
					upstream = "-"
				}
				fmt.Fprintf(os.Stdout, "%s\t%s\t%s\t%s\t%s\t%s\n", status.Service, status.Server, status.State, status.Container, ports, upstream)
			}
			if len(statuses) == 0 {
				ui.Info("No managed containers found")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "limit status to one server")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")

	return cmd
}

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

func newStartCmd(global *globalFlags) *cobra.Command {
	var server string
	var all bool

	cmd := &cobra.Command{
		Use:   "start <service|--all>",
		Short: "Start services",
		Args:  serviceControlArgs(&all),
		RunE: reportedRun(global, "Start services", "Start completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunStart(cmd.Context(), file, serviceArg(args), server, all)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	cmd.Flags().BoolVar(&all, "all", false, "apply to all services")
	return cmd
}

func newStopCmd(global *globalFlags) *cobra.Command {
	var server string
	var all bool

	cmd := &cobra.Command{
		Use:   "stop <service|--all>",
		Short: "Stop services",
		Args:  serviceControlArgs(&all),
		RunE: reportedRun(global, "Stop services", "Stop completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunStop(cmd.Context(), file, serviceArg(args), server, all)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	cmd.Flags().BoolVar(&all, "all", false, "apply to all services")
	return cmd
}

func newRestartCmd(global *globalFlags) *cobra.Command {
	var server string
	var all bool

	cmd := &cobra.Command{
		Use:   "restart <service|--all>",
		Short: "Restart services",
		Args:  serviceControlArgs(&all),
		RunE: reportedRun(global, "Restart services", "Restart completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunRestart(cmd.Context(), file, serviceArg(args), server, all)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	cmd.Flags().BoolVar(&all, "all", false, "apply to all services")
	return cmd
}

func newRemoveCmd(global *globalFlags) *cobra.Command {
	var server string
	var all bool
	var volumes bool

	cmd := &cobra.Command{
		Use:   "remove <service|--all>",
		Short: "Remove services",
		Args:  serviceControlArgs(&all),
		RunE: reportedRun(global, "Remove services", "Remove completed", func(cmd *cobra.Command, reporter *ui.Reporter, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(reporter).RunRemove(cmd.Context(), file, serviceArg(args), server, all, volumes)
		}),
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	cmd.Flags().BoolVar(&all, "all", false, "apply to all services")
	cmd.Flags().BoolVar(&volumes, "volumes", false, "remove anonymous volumes")
	return cmd
}

func serviceControlArgs(all *bool) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if *all {
			return maximumNArgs(0)(cmd, args)
		}
		return exactArgs(1)(cmd, args)
	}
}

func serviceArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func reportedRun(global *globalFlags, start string, success string, run func(*cobra.Command, *ui.Reporter, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		reporter := newReporter(global)
		defer reporter.Close()
		reporter.Start("%s", start)
		err := run(cmd, reporter, args)
		if err != nil {
			return reporter.Failed(err)
		}
		reporter.Success("%s", success)
		return nil
	}
}
