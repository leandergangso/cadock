package cmd

import (
	"os"

	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

var logger *ui.Logger

var rootCmd = &cobra.Command{
	Use:           "cadock",
	Short:         "Caddy-native Docker deployment CLI",
	Long:          "cadock deploys container apps to VPS servers using Docker, Caddy Admin API and age-encrypted secrets.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

var (
	deployFile string
	verbose    bool
	dryRun     bool
	version    = "DEV"
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&deployFile, "file", "f", "deploy.yaml", "Path to deploy.yaml")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Show command output and debug details")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Print intended actions without changing servers")
	rootCmd.PersistentFlags().StringVar(&version, "version", "", "Current cadock version")
}

func Execute() {
	logger = ui.NewLogger(verbose)

	err := rootCmd.Execute()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

//func Execute() {
//	logger = ui.NewLogger(verbose)
//
//	if configPath == "" {
//		configPath = ".cadock/deploy.yaml"
//	}
//
//	err := rootCmd.Execute()
//	if err != nil {
//		logger.Error(err.Error())
//		//logger.Summary(os.Stderr)
//		os.Exit(1)
//	}
//
//	logger.Summary(os.Stderr)
//}
