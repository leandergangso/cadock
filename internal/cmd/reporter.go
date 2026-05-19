package cmd

import (
	"os"

	"github.com/leandergangso/cadock/internal/ui"
)

func newReporter(global *globalFlags) *ui.Reporter {
	return ui.NewReporter(os.Stderr, ui.ReporterOptions{
		NoColor: global.NoColor,
	})
}
