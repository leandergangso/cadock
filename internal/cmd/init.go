package cmd

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// InitFlags contains flags for the init command.
type InitFlags struct {
	Name  string
	Force bool
}

// newInitCmd creates a starter deploy.yaml and .cadock directory.
func newInitCmd(GlobalFlags) *cobra.Command {
	var flags InitFlags

	command := &cobra.Command{
		Use:   "init",
		Short: "Create deploy.yaml and .cadock files",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(cmd, flags)
		},
	}

	command.Flags().StringVar(&flags.Name, "name", "myapp", "project name")
	command.Flags().BoolVar(&flags.Force, "force", false, "overwrite existing files")

	return command
}

func runInit(cmd *cobra.Command, flags InitFlags) error {
	err := os.MkdirAll(".cadock", 0o755)
	if err != nil {
		return err
	}

	deployPath := "deploy.yaml"
	_, err = os.Stat(deployPath)
	if err == nil && !flags.Force {
		return errors.New("deploy.yaml already exists; use --force to overwrite")
	}

	content := []byte(`# yaml-language-server: $schema=.cadock/schema.json

name: ` + flags.Name + `

registry:
  server: ghcr.io
  username: your-user
  password: REGISTRY_PASSWORD

servers:
  web:
    hosts: [services]

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt

services:
  api:
    image: namespace/image
    build:
      context: .
      dockerfile: Dockerfile
    hosts: [web]
    port: 8080
    caddy:
      domains: [api.example.com]
`)
	err = os.WriteFile(deployPath, content, 0o644)
	if err != nil {
		return err
	}

	secretPath := filepath.Join(".cadock", "secrets.env")
	_, err = os.Stat(secretPath)
	if err != nil || flags.Force {
		content = []byte(`# Used by registry.password in deploy.yaml
REGISTRY_PASSWORD=

# Add application secrets here
DATABASE_URL=
SECRET_KEY=
JWT_SECRET=
`)
		err = os.WriteFile(secretPath, content, 0o644)
		if err != nil {
			return err
		}
	}

	recipientsPath := filepath.Join(".cadock", "recipients.txt")
	_, err = os.Stat(recipientsPath)
	if err != nil || flags.Force {
		// TODO: perhaps also generate an initial age key ?
		// key, err := secret.GenerateKey()
		// if err != nil {
		//     return err
		// }
		// get user config space, create cadock dir and save age key there
		content = []byte(`# Add age recipients here`)
		err = os.WriteFile(recipientsPath, content, 0o644)
		if err != nil {
			return err
		}
	}

	schemaPath := filepath.Join(".cadock", "schema.json")
	_, err = os.Stat(schemaPath)
	if err != nil || flags.Force {
		err = deploy.WriteJSONSchema(schemaPath)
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

	return ui.Success(cmd, "Created deploy.yaml and .cadock/")
}
