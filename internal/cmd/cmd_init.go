package cmd

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

type initFlags struct {
	Name  string
	Force bool
}

func newInitCmd(global *globalFlags) *cobra.Command {
	flags := new(initFlags)

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create deploy.yaml and .cadock files",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(cmd, global, flags)
		},
	}

	cmd.Flags().StringVar(&flags.Name, "name", "myapp", "project name")
	cmd.Flags().BoolVar(&flags.Force, "force", false, "overwrite existing files")

	return cmd
}

func runInit(cmd *cobra.Command, global *globalFlags, flags *initFlags) error {
	err := os.MkdirAll(".cadock", 0o755)
	if err != nil {
		return err
	}

	deployPath := "deploy.yaml"
	_, err = os.Stat(deployPath)
	if err == nil && !flags.Force {
		return errors.New("files already exists; use --force to overwrite")
	}

	content := []byte(`# yaml-language-server: $schema=.cadock/schema.json

version: 0

name: ` + flags.Name + `

registry:
  server: ghcr.io
  username: your-username
  password: REGISTRY_PASSWORD

servers:
  api:
    hosts: [server-ip, ssh-alias]

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt

services:
  api:
    image: namespace/image
    build:
      context: .
      dockerfile: Dockerfile
    hosts: [api]
    ports:
      - target: 8080
	    public: true
    healthcheck:
      path: /up
    caddy:
      domains: [api.example.com]
`)
	err = os.WriteFile(deployPath, content, 0o644)
	if err != nil {
		return err
	}
	ui.Success(cmd, "Created deploy.yaml config file")

	recipientsPath := filepath.Join(".cadock", "recipients.txt")
	result, err := secret.EnsureRecipientsFile(recipientsPath, flags.Force)
	if err != nil {
		return err
	}
	if result.Identity.Created {
		ui.Success(cmd, "Created local age identity: %s", result.Identity.Path)
	}
	if result.Created {
		ui.Success(cmd, "Created age recipients file: %s", recipientsPath)
	}

	secretPath := filepath.Join(".cadock", "secrets.env.age")
	_, err = os.Stat(secretPath)
	if err != nil || flags.Force {
		// FIX: set defalut value for init secret file
		// content := []byte("# deploy secrets\nREGISTRY_PASSWORD=mysecret\n\n# app secrets\nSECRET=mysecret")
		err = secret.Rekey(global.ConfigPath)
		if err != nil {
			return err
		}
		ui.Success(cmd, "Created encrypted secret file: %s (edit with: 'cadock secret edit')", secretPath)
	}

	schemaPath := filepath.Join(".cadock", "schema.json")
	_, err = os.Stat(schemaPath)
	if err != nil || flags.Force {
		err = config.WriteJSONSchema(schemaPath)
		if err != nil {
			return err
		}
	}

	gitignorePath := filepath.Join(".cadock", ".gitignore")
	_, err = os.Stat(gitignorePath)
	if err != nil || flags.Force {
		content = []byte(`# Plaintext secrets
*.env
*.env.local
*.env.tmp
*.decrypted
*.plain

# Temporary files
*.tmp
*.bak
`)
		err = os.WriteFile(gitignorePath, content, 0o644)
		if err != nil {
			return err
		}
	}

	ui.Info(cmd, "Your project is ready!")
	return nil
}
