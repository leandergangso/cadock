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

func newInitCmd(*globalFlags) *cobra.Command {
	var flags struct {
		Name  string
		Force bool
	}

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create deploy.yaml and .cadock files",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(flags.Name, flags.Force)
		},
	}

	cmd.Flags().StringVar(&flags.Name, "name", "myapp", "project name")
	cmd.Flags().BoolVar(&flags.Force, "force", false, "overwrite existing files")

	return cmd
}

func runInit(name string, force bool) error {
	err := os.MkdirAll(".cadock", 0o755)
	if err != nil {
		return err
	}

	deployPath := "deploy.yaml"
	_, err = os.Stat(deployPath)
	if err == nil && !force {
		return errors.New("files already exists; use --force to overwrite")
	}

	content := `# yaml-language-server: $schema=.cadock/schema.json

name: ` + name + `

registry:
  server: ghcr.io
  username: your-username
  password: REGISTRY_TOKEN

servers:
  api:
    host: server-ip
  web:
    host: ssh-alias

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt

services:
  myapi:
    image: namespace/image
    build:
      context: .
      dockerfile: Dockerfile
    servers: [api, web]
    caddy:
      domains: [api.example.com]
      upstream_port: 8080
      healthcheck:
        path: /up
`
	err = os.WriteFile(deployPath, []byte(content), 0o644)
	if err != nil {
		return err
	}
	ui.Success("Created deploy.yaml config file")

	recipientsPath := filepath.Join(".cadock", "recipients.txt")
	result, err := secret.EnsureRecipientsFile(recipientsPath, force)
	if err != nil {
		return err
	}
	if result.Identity.Created {
		ui.Success("Created local age identity: %s", result.Identity.Path)
	}
	if result.Created {
		ui.Success("Created age recipients file: %s", recipientsPath)
	}

	secretPath := filepath.Join(".cadock", "secrets.env.age")
	secretMissing := false
	_, err = os.Stat(secretPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		secretMissing = true
	}
	if secretMissing || force {
		err = secret.Rekey(deployPath)
		if err != nil {
			return err
		}
		if secretMissing {
			err = secret.Set(deployPath, "REGISTRY_TOKEN", "")
			if err != nil {
				return err
			}
		}
		ui.Success("Created encrypted secret file: %s (edit with: 'cadock secret edit')", secretPath)
	}

	schemaPath := filepath.Join(".cadock", "schema.json")
	_, err = os.Stat(schemaPath)
	if err != nil || force {
		err = config.WriteJSONSchema(schemaPath)
		if err != nil {
			return err
		}
	}

	gitignorePath := filepath.Join(".cadock", ".gitignore")
	_, err = os.Stat(gitignorePath)
	if err != nil || force {
		content = `# Plaintext secrets
*.env
*.env.local
*.env.tmp
*.decrypted
*.plain

# Temporary files
*.tmp
*.bak
`
		err = os.WriteFile(gitignorePath, []byte(content), 0o644)
		if err != nil {
			return err
		}
	}

	ui.Info("Your project is ready!")
	return nil
}
