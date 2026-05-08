package cmd

import (
	"context"

	"github.com/leandergangso/cadock/internal/manager"
	"github.com/spf13/cobra"
)

var (
	manageTarget  string
	manageService string
	manageServer  string
	logsTail      int
	logsFollow    bool
)

var statusCmd = &cobra.Command{
	Use:   "status [target] [service]",
	Short: "Show containers for a service",
	Args:  cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetName, file, err := resolveTarget(args, manageTarget)
		if err != nil {
			return err
		}
		target, _ := file.Target(targetName)
		serviceName, err := resolveService(target, args, 1, manageService)
		if err != nil {
			return err
		}
		svc := target.Services[serviceName]
		serverName, err := resolveServer(target, svc, manageServer)
		if err != nil {
			return err
		}
		return manager.New(manager.Options{ConfigPath: deployFile, Target: targetName, Service: serviceName, Server: serverName}).Status(context.Background())
	},
}

var logsCmd = &cobra.Command{
	Use:   "logs [target] [service]",
	Short: "Show logs for the active container",
	Args:  cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetName, file, err := resolveTarget(args, manageTarget)
		if err != nil {
			return err
		}
		target, _ := file.Target(targetName)
		serviceName, err := resolveService(target, args, 1, manageService)
		if err != nil {
			return err
		}
		svc := target.Services[serviceName]
		serverName, err := resolveServer(target, svc, manageServer)
		if err != nil {
			return err
		}
		return manager.New(manager.Options{ConfigPath: deployFile, Target: targetName, Service: serviceName, Server: serverName, Tail: logsTail, Follow: logsFollow}).Logs(context.Background())
	},
}

var restartCmd = &cobra.Command{
	Use:   "restart [target] [service]",
	Short: "Restart the active container for a service",
	Args:  cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetName, file, err := resolveTarget(args, manageTarget)
		if err != nil {
			return err
		}
		target, _ := file.Target(targetName)
		serviceName, err := resolveService(target, args, 1, manageService)
		if err != nil {
			return err
		}
		svc := target.Services[serviceName]
		serverName, err := resolveServer(target, svc, manageServer)
		if err != nil {
			return err
		}
		return manager.New(manager.Options{ConfigPath: deployFile, Target: targetName, Service: serviceName, Server: serverName}).Restart(context.Background())
	},
}

func init() {
	for _, c := range []*cobra.Command{statusCmd, logsCmd, restartCmd} {
		c.Flags().StringVarP(&manageTarget, "target", "t", "", "Target name; if omitted, an interactive picker is shown")
		c.Flags().StringVarP(&manageService, "service", "s", "", "Service name; if omitted, an interactive picker is shown")
		c.Flags().StringVar(&manageServer, "server", "", "Server name; if omitted, an interactive picker is shown")
		rootCmd.AddCommand(c)
	}
	logsCmd.Flags().IntVar(&logsTail, "tail", 100, "Number of log lines to show")
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "Follow logs")
}
