package main

import (
	"os"

	"github.com/leandergangso/cadock/internal/cmd"
	"github.com/leandergangso/cadock/internal/ui"
)

// main creates and executes the root command.
func main() {
	root := cmd.NewRootCmd()

	err := root.Execute()
	if err != nil {
		ui.PrintError(os.Stderr, err)
		os.Exit(1)
	}
}
