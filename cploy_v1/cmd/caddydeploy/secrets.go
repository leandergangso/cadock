package caddydeploy

import (
	"fmt"
	"os"

	secretspkg "github.com/leander/caddydeploy/internal/secrets"
	"github.com/spf13/cobra"
)

var secretsCmd = &cobra.Command{
	Use:   "secrets",
	Short: "Encrypt and decrypt age secret files",
}

var secretsDecryptCmd = &cobra.Command{
	Use:   "decrypt <file>",
	Short: "Decrypt an age file to stdout",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		identity, _ := cmd.Flags().GetString("identity")
		plaintext, err := secretspkg.DecryptFile(args[0], identity)
		if err != nil {
			return err
		}
		fmt.Print(string(plaintext))
		return nil
	},
}

var secretsEncryptCmd = &cobra.Command{
	Use:   "encrypt <input> <output>",
	Short: "Encrypt a file with age recipients",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		recipients, _ := cmd.Flags().GetStringArray("recipient")
		if len(recipients) == 0 {
			return fmt.Errorf("at least one --recipient is required")
		}
		plaintext, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		return secretspkg.EncryptFile(args[1], plaintext, recipients)
	},
}

func init() {
	secretsDecryptCmd.Flags().String("identity", "", "Path to age identity file; defaults to CADDYDEPLOY_AGE_IDENTITY or ~/.config/caddydeploy/age.txt")
	secretsEncryptCmd.Flags().StringArray("recipient", nil, "age recipient; may be passed multiple times")
	secretsCmd.AddCommand(secretsDecryptCmd, secretsEncryptCmd)
	rootCmd.AddCommand(secretsCmd)
}
