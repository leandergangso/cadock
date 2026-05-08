package cmd

import (
	"fmt"
	"github.com/leander/cadock/internal/deploy"
	secretspkg "github.com/leander/cadock/internal/secrets"
	"github.com/spf13/cobra"
	"os"
)

var secretsCmd = &cobra.Command{Use: "secrets", Short: "Manage age-encrypted dotenv secrets"}
var secretsDecryptCmd = &cobra.Command{Use: "decrypt <file>", Short: "Decrypt age file to stdout", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
	b, err := secretspkg.DecryptFile(args[0], settings.AgeIdentityPath)
	if err != nil {
		return err
	}
	fmt.Print(string(b))
	return nil
}}
var secretsEncryptCmd = &cobra.Command{Use: "encrypt <input> <output>", Short: "Encrypt file using --recipient", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
	rec, _ := cmd.Flags().GetStringArray("recipient")
	b, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	return secretspkg.EncryptFile(args[1], b, rec)
}}
var secretsEncryptTargetCmd = &cobra.Command{Use: "encrypt-target <target> <input>", Short: "Encrypt input using target recipients", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
	f, err := deploy.Load(configPath)
	if err != nil {
		return err
	}
	t, err := f.Target(args[0])
	if err != nil {
		return err
	}
	b, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	return secretspkg.EncryptFile(t.Secrets.File, b, t.Secrets.Recipients)
}}

func init() {
	secretsEncryptCmd.Flags().StringArray("recipient", nil, "age recipient; repeatable")
	secretsCmd.AddCommand(secretsDecryptCmd, secretsEncryptCmd, secretsEncryptTargetCmd)
	rootCmd.AddCommand(secretsCmd)
}
