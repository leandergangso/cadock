package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/leandergangso/cadock/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCmd(*globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show current version",
		RunE: func(cmd *cobra.Command, args []string) error {
			// NOTE: later add check for new version
			info := version.Get()
			ui.Line(cmd, "%s %s", cmd.Name(), info.Version)
			ui.Line(cmd, "commit %s", info.Commit)
			ui.Line(cmd, "built  %s", info.Date)
			return nil
		},
	}
	return cmd
}
