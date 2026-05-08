package main

import (
	"fmt"
	"os"

	"github.com/leandergangso/cadock/internal/cmd"
)

// main creates the root command and exits with a non-zero code on failure.
func main() {
	root := cmd.NewRootCommand()
	err := root.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
