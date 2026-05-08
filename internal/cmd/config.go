package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{Use: "config", Short: "Inspect deploy configuration"}
var configPrintCmd = &cobra.Command{Use: "print [target]", Short: "Print normalized config as JSON", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
	f, err := deploy.Load(deployFile)
	if err != nil {
		return err
	}
	var out any = f
	if len(args) == 1 {
		out, err = f.Target(args[0])
		if err != nil {
			return err
		}
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
	return nil
}}

func init() { configCmd.AddCommand(configPrintCmd); rootCmd.AddCommand(configCmd) }
