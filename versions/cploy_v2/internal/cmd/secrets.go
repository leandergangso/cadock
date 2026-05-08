package cmd

import (
	"fmt"
	"os"

	"github.com/leander/cadock/internal/deploy"
	secretspkg "github.com/leander/cadock/internal/secrets"
	"github.com/spf13/cobra"
)

var secretsCmd = &cobra.Command{Use: "secrets", Short: "Encrypt and decrypt age secret files"}

var secretsDecryptCmd = &cobra.Command{
	Use:   "decrypt <file>",
	Short: "Decrypt an age file to stdout",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		plaintext, err := secretspkg.DecryptFile(args[0], settings.AgeIdentityPath)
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
		plaintext, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		return secretspkg.EncryptFile(args[1], plaintext, recipients)
	},
}

var secretsEncryptTargetCmd = &cobra.Command{
	Use:   "encrypt-target <target> <input>",
	Short: "Encrypt input using recipients from deploy.yaml target secrets",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		file, err := deploy.Load(configPath)
		if err != nil {
			return err
		}
		target, err := file.Target(args[0])
		if err != nil {
			return err
		}
		plaintext, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		return secretspkg.EncryptFile(target.Secrets.File, plaintext, target.Secrets.Recipients)
	},
}

func init() {
	secretsEncryptCmd.Flags().StringArray("recipient", nil, "age recipient; may be passed multiple times")
	secretsCmd.AddCommand(secretsDecryptCmd, secretsEncryptCmd, secretsEncryptTargetCmd)
	rootCmd.AddCommand(secretsCmd)
}
