package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
)

func newHashCmd(*globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hash <string>",
		Short: "Hash password with bcrypt",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHash(args[0])
		},
	}

	return cmd
}

func runHash(value string) error {
	pw, err := bcrypt.GenerateFromPassword([]byte(value), 12)
	if err != nil {
		return err
	}
	ui.Info("Hashed password")
	ui.Line("%s", pw)
	return nil
}
