package cmd

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/spf13/cobra"
)

func newCaddyCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "caddy",
		Short: "Inspect remote Caddy state",
	}

	cmd.AddCommand(
		newCaddyConfigCmd(global),
	)

	return cmd
}

func newCaddyConfigCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config <server>",
		Short: "Print remote Caddy config",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			server, ok := file.Servers[args[0]]
			if !ok {
				return fmt.Errorf("unknown server %q", args[0])
			}

			sshRunner := run.NewSSH(server.Host, server.User, server.Port, nil)
			script := `
if command -v jq >/dev/null 2>&1; then
	curl -fsS http://127.0.0.1:2019/config/ | jq .
else
	curl -fsS http://127.0.0.1:2019/config/
fi
`
			res, err := sshRunner.Run(cmd.Context(), "caddy config", script)
			if err != nil {
				return err
			}
			fmt.Print(res.StdoutRaw)
			return nil
		},
	}

	return cmd
}
