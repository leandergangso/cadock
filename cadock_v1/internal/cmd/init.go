package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func newInitCommand(app *App) *cobra.Command {
	var name string
	var force bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create deploy.yaml and .cadock files",
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				name = "myapp"
			}

			err := ensureFileDoesNotExist(app.File, force)
			if err != nil {
				return err
			}

			err = os.MkdirAll(".cadock", 0o755)
			if err != nil {
				return err
			}

			content := []byte("name: " + name + "\n\nregistry:\n  server: ghcr.io\n  username: your-user\n  password: REGISTRY_PASSWORD\n\nservers:\n  web:\n    hosts: [services]\n\nsecrets:\n  file: .cadock/production.env.age\n  recipients: .cadock/production.recipients\n\nservices:\n  api:\n    image: your-user/" + name + "\n    build: .\n    hosts: [web]\n    port: 8080\n    caddy:\n      domains: [api.example.com]\n")

			err = os.WriteFile(app.File, content, 0o644)
			if err != nil {
				return err
			}

			schemaPath := filepath.Join(".cadock", "schema.json")
			return os.WriteFile(schemaPath, []byte("{}\n"), 0o644)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "project name")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing files")

	return cmd
}
