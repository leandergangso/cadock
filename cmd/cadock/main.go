package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/leandergangso/cadock/internal/cmd"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/ui"
)

// main creates and executes the root command.
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	root := cmd.NewRootCmd()
	err := root.ExecuteContext(ctx)
	if err != nil {
		_, ok := errors.AsType[*plan.ExecutionError](err)
		if !ok {
			ui.PrintError(err)
		}
		os.Exit(1)
	}
}
