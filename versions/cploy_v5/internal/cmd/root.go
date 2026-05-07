package cmd

import (
	"fmt"
	"os"

	appconfig "github.com/leander/cploy/internal/config"
	"github.com/spf13/cobra"
)

var configPath string
var dryRun bool
var settings appconfig.Settings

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
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Path to deploy.yaml")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Print intended actions without changing servers")
}
