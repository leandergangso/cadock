package caddydeploy

import (
	"encoding/json"
	"fmt"

	"github.com/leander/caddydeploy/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Inspect deploy configuration",
}

var configPrintCmd = &cobra.Command{
	Use:   "print [target]",
	Short: "Print resolved deploy configuration as JSON",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return err
		}

		if len(args) == 1 {
			target, err := cfg.ResolveTarget(args[0])
			if err != nil {
				return err
			}
			b, _ := json.MarshalIndent(target, "", "  ")
			fmt.Println(string(b))
			return nil
		}

		b, _ := json.MarshalIndent(cfg, "", "  ")
		fmt.Println(string(b))
		return nil
	},
}

func init() {
	configCmd.AddCommand(configPrintCmd)
	rootCmd.AddCommand(configCmd)
}
