package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// InitFlags contains flags for the init command.
type InitFlags struct {
	Name  string
	Force bool
}

func newInitCommand(global *GlobalFlags) *cobra.Command {
	flags := &InitFlags{}

	command := &cobra.Command{
		Use:   "init",
		Short: "Create a starter deploy.yaml and .cadock directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(flags, global)
		},
	}

	command.Flags().StringVar(&flags.Name, "name", "myapp", "project name")
	command.Flags().BoolVar(&flags.Force, "force", false, "overwrite existing files")

	return command
}

func runInit(flags *InitFlags, global *GlobalFlags) error {
	err := os.MkdirAll(".cadock", 0o755)
	if err != nil {
		return err
	}

	deployPath := global.File
	if deployPath == "" {
		deployPath = "deploy.yaml"
	}

	err = writeFileOnce(deployPath, starterDeployYAML(flags.Name), flags.Force)
	if err != nil {
		return err
	}

	err = writeFileOnce(filepath.Join(".cadock", "production.recipients"), "# age recipients\n", flags.Force)
	if err != nil {
		return err
	}

	fmt.Printf("created %s\n", deployPath)
	fmt.Println("created .cadock/production.recipients")

	return nil
}

func writeFileOnce(path string, content string, force bool) error {
	_, err := os.Stat(path)
	if err == nil && !force {
		return fmt.Errorf("%s already exists; use --force to overwrite", path)
	}

	if err != nil && !os.IsNotExist(err) {
		return err
	}

	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil && filepath.Dir(path) != "." {
		return err
	}

	return os.WriteFile(path, []byte(content), 0o644)
}

func starterDeployYAML(name string) string {
	return fmt.Sprintf(`name: %s

registry:
  server: ghcr.io
  username: your-username
  password: REGISTRY_PASSWORD

servers:
  web:
    hosts: [services]

secrets:
  file: .cadock/production.env.age
  recipients: .cadock/production.recipients

services:
  api:
    image: your-username/%s
    build: .
    hosts: [web]
    port: 8080
    env_file: .env.production
    secrets:
      - DATABASE_URL
    caddy:
      domains: [api.example.com]

accessories: {}
`, name, name)
}
