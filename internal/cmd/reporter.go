package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newReporter(cmd *cobra.Command, global *globalFlags) *ui.Reporter {
	return ui.NewReporter(cmd.ErrOrStderr(), ui.ReporterOptions{
		Verbose: global.Verbose,
		NoColor: global.NoColor,
	})
}
