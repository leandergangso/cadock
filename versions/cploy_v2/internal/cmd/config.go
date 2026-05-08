package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/leander/cadock/internal/deploy"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{Use: "config", Short: "Inspect deploy configuration"}

var configPrintCmd = &cobra.Command{
	Use:   "print [target]",
	Short: "Print resolved deploy configuration as JSON",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		file, err := deploy.Load(configPath)
		if err != nil {
			return err
		}
		var out any = file
		if len(args) == 1 {
			out, err = file.Target(args[0])
			if err != nil {
				return err
			}
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	},
}

func init() {
	configCmd.AddCommand(configPrintCmd)
	rootCmd.AddCommand(configCmd)
}
