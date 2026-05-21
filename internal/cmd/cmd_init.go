package cmd

import (
	"errors"
	"os"
	"strings"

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
	err := os.MkdirAll(config.DefaultCadockDir, 0o755)
	if err != nil {
		return err
	}

	deployPath := config.DefaultDeployPath
	_, err = os.Stat(deployPath)
	if err == nil && !force {
		return errors.New("files already exists; use --force to overwrite")
	}

	content := initDeployYAML(name)
	err = os.WriteFile(deployPath, []byte(content), 0o644)
	if err != nil {
		return err
	}
	ui.Success("Created %s config file", deployPath)

	paths, err := config.ResolveSecretPaths(deployPath)
	if err != nil {
		return err
	}

	result, err := secret.EnsureRecipientsFile(paths.RecipientsFile, force)
	if err != nil {
		return err
	}
	if result.Identity.Created {
		ui.Success("Created local age identity: %s", result.Identity.Path)
	}
	if result.Created {
		ui.Success("Created age recipients file: %s", paths.RecipientsFile)
	}

	secretMissing := false
	_, err = os.Stat(paths.SecretsFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		secretMissing = true
	}
	if secretMissing || force {
		err = secret.Rekey(paths.SecretsFile, paths.RecipientsFile)
		if err != nil {
			return err
		}
		if secretMissing {
			err = secret.Set(paths.SecretsFile, paths.RecipientsFile, "REGISTRY_TOKEN", "")
			if err != nil {
				return err
			}
		}
		ui.Success("Created encrypted secret file: %s (edit with: 'cadock secret edit')", paths.SecretsFile)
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

func initDeployYAML(name string) string {
	return `# yaml-language-server: $schema=` + config.DefaultSchemaPath + `

name: ` + strings.TrimSpace(name) + `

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
  file: ` + config.DefaultSecretsFile + `
  recipients: ` + config.DefaultRecipientsFile + `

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
