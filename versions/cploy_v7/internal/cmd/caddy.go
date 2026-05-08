package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/leander/cadock/internal/caddy"
	"github.com/spf13/cobra"
)

func init() {
	caddyCmd.AddCommand(caddyGetCmd, caddyPatchCmd)
	rootCmd.AddCommand(caddyCmd)
}

var caddyCmd = &cobra.Command{
	Use:   "caddy",
	Short: "Interact with a local Caddy Admin API",
}

var caddyGetCmd = &cobra.Command{
	Use:  "get <admin-api-url> <path>",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var out any
		path := strings.TrimLeft(args[1], "/")
		client := caddy.New(args[0])
		var err error
		if strings.HasPrefix(path, "id/") {
			err = client.Raw(ctx, "GET", "/"+path, nil, &out)
		} else {
			err = client.Get(ctx, path, &out)
		}
		if err != nil {
			return err
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	},
}

var caddyPatchCmd = &cobra.Command{
	Use:  "patch <admin-api-url> <path> <json-file>",
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		b, err := os.ReadFile(args[2])
		if err != nil {
			return err
		}
		var body any
		if err := json.Unmarshal(b, &body); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		path := strings.TrimLeft(args[1], "/")
		if strings.HasPrefix(path, "id/") {
			return caddy.New(args[0]).Raw(ctx, "PATCH", "/"+path, body, nil)
		}
		return caddy.New(args[0]).Patch(ctx, path, body)
	},
}
