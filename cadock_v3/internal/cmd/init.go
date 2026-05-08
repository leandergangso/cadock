package cmd

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// InitFlags contains flags for the init command.
type InitFlags struct {
	Name  string
	Force bool
}

// newInitCmd creates a starter deploy.yaml and .cadock directory.
func newInitCmd(global *GlobalFlags) *cobra.Command {
	flags := &InitFlags{Name: "myapp"}

	command := &cobra.Command{
		Use:   "init",
		Short: "Create deploy.yaml and .cadock files",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(cmd, flags)
		},
	}

	command.Flags().StringVar(&flags.Name, "name", flags.Name, "project name")
	command.Flags().BoolVar(&flags.Force, "force", false, "overwrite existing files")

	return command
}

// runInit writes starter files for a new Cadock project.
func runInit(cmd *cobra.Command, flags *InitFlags) error {
	err := os.MkdirAll(".cadock", 0o755)
	if err != nil {
		return err
	}

	deployPath := "deploy.yaml"
	_, err = os.Stat(deployPath)
	if err == nil && !flags.Force {
		return errors.New("deploy.yaml already exists; use --force to overwrite")
	}

	content := []byte(`name: ` + flags.Name + `

registry:
  server: ghcr.io
  username: your-user
  password: REGISTRY_PASSWORD

servers:
  web:
    hosts: [services]

secrets:
  file: .cadock/production.env.age
  recipients: .cadock/production.recipients

services:
  api:
    image: your-user/your-image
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

	recipientsPath := filepath.Join(".cadock", "production.recipients")
	_, err = os.Stat(recipientsPath)
	if err != nil {
		err = os.WriteFile(recipientsPath, []byte("# Add age recipients here\n"), 0o644)
		if err != nil {
			return err
		}
	}

	return ui.Success(cmd, "Created deploy.yaml and .cadock/")
}
