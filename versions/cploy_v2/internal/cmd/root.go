package cmd

import (
	"fmt"
	"os"

	appconfig "github.com/leander/cadock/internal/config"
	"github.com/spf13/cobra"
)

var configPath string
var settings appconfig.Settings

var rootCmd = &cobra.Command{
	Use:   "cadock",
	Short: "Caddy-native Docker deployment CLI",
	Long:  "cadock deploys container apps to VPS servers using Docker, Caddy Admin API, and age-encrypted secrets.",
}

func Execute() {
	var err error
	settings, err = appconfig.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if configPath == "" {
		configPath = settings.ConfigPath
	}
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Path to deploy.yaml")
}
