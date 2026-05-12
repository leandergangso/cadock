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

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	root := cmd.NewRootCmd()
	err := root.ExecuteContext(ctx)
	if err != nil {
		uiErr, ok := errors.AsType[*ui.ReporterError](err)
		if ok {
			os.Exit(uiErr.ExitCode())
		}
		if errors.Is(err, context.Canceled) {
			ui.PrintError(fmt.Errorf("interrupted"))
			os.Exit(130)
		}
		ui.PrintError(err)
		os.Exit(1)
	}
}
