package caddydeploy

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "caddydeploy",
	Short: "Caddy-native Docker deployment CLI",
	Long:  "A small Caddy-native deployment CLI for Docker containers, age-encrypted secrets, and zero-downtime blue/green deploys.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "deploy.yaml", "Path to deploy.yaml")
}
