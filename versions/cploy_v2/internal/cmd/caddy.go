package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/leander/cadock/internal/caddy"
	"github.com/spf13/cobra"
)

var caddyCmd = &cobra.Command{Use: "caddy", Short: "Interact with Caddy Admin API"}

var caddyGetCmd = &cobra.Command{
	Use:   "get <admin-api-url> <config-path>",
	Short: "Read a Caddy config path, e.g. caddy get http://localhost:2019 apps/http/servers",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var out any
		if err := caddy.New(args[0]).Get(ctx, args[1], &out); err != nil {
			return err
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	},
}

var caddyPatchCmd = &cobra.Command{
	Use:   "patch <admin-api-url> <config-path> <json-file>",
	Short: "Patch a Caddy config path with JSON",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := os.ReadFile(args[2])
		if err != nil {
			return err
		}
		var body any
		if err := json.Unmarshal(data, &body); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return caddy.New(args[0]).Patch(ctx, args[1], body)
	},
}

func init() {
	caddyCmd.AddCommand(caddyGetCmd, caddyPatchCmd)
	rootCmd.AddCommand(caddyCmd)
}
