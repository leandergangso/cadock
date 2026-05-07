package cmd

import (
	"fmt"
	"os"

	appconfig "github.com/leander/cploy/internal/config"
	"github.com/leander/cploy/internal/ui"
	"github.com/spf13/cobra"
)

var configPath string
var dryRun bool
var verbose bool
var settings appconfig.Settings
var logger *ui.Logger

var rootCmd = &cobra.Command{
	Use:   "cploy",
	Short: "Caddy-native Docker deployment CLI",
	Long:  "cploy deploys container apps to VPS servers using Docker, Caddy Admin API and age-encrypted secrets.",
}

func Execute() {
	var err error
	settings, err = appconfig.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if configPath == "" {
		configPath = settings.DeployConfigPath
	}
	if dryRun || settings.DryRun {
		dryRun = true
	}
	logger = ui.NewLogger(verbose)
	if err := rootCmd.Execute(); err != nil {
		logger.Error(err.Error())
		logger.Summary(os.Stderr)
		os.Exit(1)
	}
	logger.Summary(os.Stderr)
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Path to deploy.yaml")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Print intended actions without changing servers")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Show command output and debug details")
}
