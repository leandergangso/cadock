package cmd

import (
	"fmt"
	"os"

	"github.com/leander/cadock/internal/config"
	"github.com/leander/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Path to deploy.yaml")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Print intended actions without changing servers")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Show command output and debug details")
}

var configPath string
var dryRun bool
var verbose bool
var cfg config.Config
var log *ui.Logger

var rootCmd = &cobra.Command{
	Use:   "cadock",
	Short: "Caddy-native Docker deployment CLI",
	Long:  "cadock deploys container apps to VPS servers using Docker, Caddy Admin API and age-encrypted secrets.",
}

func Execute() {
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
	log = ui.NewLogger(verbose)
	if err := rootCmd.Execute(); err != nil {
		log.Error(err.Error())
		log.Summary(os.Stderr)
		os.Exit(1)
	}
	log.Summary(os.Stderr)
}
