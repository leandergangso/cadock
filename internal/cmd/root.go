package cmd

import (
	"fmt"
	"os"

	"github.com/leandergangso/cploy/internal/config"
	"github.com/leandergangso/cploy/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Path to deploy.yaml")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Print intended actions without changing servers")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Show command output and debug details")
}

var (
	configPath string
	dryRun     bool
	verbose    bool
	cfg        config.Config
	logger     *ui.Logger

	rootCmd = &cobra.Command{
		Use:           "cploy",
		Short:         "Caddy-native Docker deployment CLI",
		Long:          "cploy deploys container apps to VPS servers using Docker, Caddy Admin API and age-encrypted secrets.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
)

func Execute() {
	// TODO: need to clean this up - perhaps only use for commands where applicable
	var err error
	cfg, err = config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if configPath == "" {
		configPath = cfg.DeployConfigPath
	}
	if dryRun || cfg.DryRun {
		dryRun = true
	}
	logger = ui.NewLogger(verbose)
	err = rootCmd.Execute()
	if err != nil {
		logger.Error(err.Error())
		//logger.Summary(os.Stderr)
		os.Exit(1)
	}
	logger.Summary(os.Stderr)
}
