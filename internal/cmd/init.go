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
		Force bool
	}

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize Cadock files for a repo",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(flags.Force)
		},
	}

	cmd.Flags().BoolVar(&flags.Force, "force", false, "overwrite existing files")

	return cmd
}

func runInit(force bool) error {
	deployPath := config.DefaultDeployPath
	_, err := os.Stat(deployPath)
	if err == nil && !force {
		return errors.New("files already exists; use --force to overwrite")
	}

	err = os.MkdirAll(config.DefaultCadockDir, 0o755)
	if err != nil {
		return err
	}

	_, created, err := config.EnsureProjectIdentity()
	if err != nil {
		return err
	}
	if created {
		ui.Success("Created identity file: %s", config.DefaultProjectIdentityFile)
	}

	username, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	username = filepath.Base(username)

	content := initDeployYAML(username)
	err = os.WriteFile(deployPath, []byte(content), 0o644)
	if err != nil {
		return err
	}
	ui.Success("Created %s config file", deployPath)

	file, err := config.Load(deployPath)
	if err != nil {
		return err
	}
	secretFile := file.Secrets.File
	recipientsFile := file.Secrets.Recipients

	result, err := secret.EnsureRecipientsFile(recipientsFile, force)
	if err != nil {
		return err
	}
	if result.Identity.Created {
		ui.Success("Created local age identity: %s", result.Identity.Path)
	}
	if result.Created {
		ui.Success("Created age recipients file: %s", recipientsFile)
	}

	secretMissing := false
	_, err = os.Stat(secretFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		secretMissing = true
	}
	if secretMissing || force {
		err = secret.Rekey(secretFile, recipientsFile)
		if err != nil {
			return err
		}
		if secretMissing {
			err = secret.Set(secretFile, recipientsFile, "REGISTRY_TOKEN", "")
			if err != nil {
				return err
			}
		}
		ui.Success("Created encrypted secret file: %s (edit with: 'cadock secret edit')", secretFile)
	}

	schemaPath := config.DefaultSchemaPath
	_, err = os.Stat(schemaPath)
	if err != nil || force {
		err = config.WriteJSONSchema(schemaPath)
		if err != nil {
			return err
		}
	}

	gitignorePath := config.DefaultGitignorePath
	_, err = os.Stat(gitignorePath)
	if err != nil || force {
		content = initGitignore()
		err = os.WriteFile(gitignorePath, []byte(content), 0o644)
		if err != nil {
			return err
		}
	}

	ui.Info("Your project is ready!")
	return nil
}

func initDeployYAML(username string) string {
	return `# yaml-language-server: $schema=` + config.DefaultSchemaPath + `

registry:
  server: ghcr.io
  username: ` + username + `
  password: REGISTRY_TOKEN

servers:
  api:
    host: server-ip
  web:
    host: ssh-alias

secrets:
  file: ` + config.DefaultSecretsFile + `
  recipients: ` + config.DefaultRecipientsFile + `

services:
  myapi:
    image: namespace/image
    build:
      context: .
      dockerfile: Dockerfile
    servers:
      - api, web
    caddy:
      domains:
        - api.example.com
      upstream_port: 8080
      healthcheck:
        path: /up

accessories:
  postgres:
    image: postgres:18
    servers:
      - api
    env:
      POSTGRES_DB: app
      POSTGRES_USER: app
    secrets:
      - POSTGRES_PASSWORD
    volumes:
      - target: /var/lib/postgresql/data
`
}

func initGitignore() string {
	return `# Plaintext secrets
*.env
*.env.local
*.env.tmp
*.decrypted
*.plain

# Temporary files
*.tmp
*.bak
`
}
