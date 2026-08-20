package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/leandergangso/cadock/internal/cmd"
	"github.com/leandergangso/cadock/internal/ui"
)

var version = "dev" // git commit short hash

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	err := cmd.NewRootCmd(version).ExecuteContext(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			ui.PrintError(fmt.Errorf("interrupted"))
			os.Exit(130)
		}
		if errors.Is(err, ui.ErrReporter) {
			os.Exit(1)
		}
		ui.PrintError(err)
		os.Exit(1)
	}
}
