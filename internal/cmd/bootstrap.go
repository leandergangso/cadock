package cmd

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/bootstrap"
	"github.com/spf13/cobra"
)

var (
	bootstrapHost       string
	bootstrapUser       string
	bootstrapPort       int
	bootstrapIdentity   string
	bootstrapDeployUser string
	bootstrapPrint      bool
	bootstrapEmail      string
)

var bootstrapCmd = &cobra.Command{
	Use:   "bootstrap",
	Short: "Create local files or prepare a VPS",
}

var bootstrapLocalCmd = &cobra.Command{
	Use:   "local [project-name]",
	Short: "Create deploy.yaml and env examples",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project := "myproject"
		if len(args) == 1 {
			project = args[0]
		}
		return bootstrap.Local(project)
	},
}

var bootstrapVPSCmd = &cobra.Command{
	Use:   "vps --host <host>",
	Short: "SSH into a VPS and install Docker, caddy-api, and a deploy user",
	RunE: func(cmd *cobra.Command, args []string) error {
		if bootstrapPrint {
			fmt.Print(bootstrap.LegacyScript())
			return nil
		}
		return bootstrap.VPS(context.Background(), bootstrap.VPSOptions{
			Host: bootstrapHost, User: bootstrapUser, Port: bootstrapPort, IdentityFile: bootstrapIdentity, DeployUser: bootstrapDeployUser, Email: bootstrapEmail,
			InstallDocker: true, InstallCaddy: true,
		})
	},
}

func init() {
	bootstrapVPSCmd.Flags().StringVar(&bootstrapHost, "host", "", "VPS hostname or IP")
	bootstrapVPSCmd.Flags().StringVar(&bootstrapUser, "user", "root", "SSH user used for bootstrap; must have sudo/root access")
	bootstrapVPSCmd.Flags().IntVar(&bootstrapPort, "port", 22, "SSH port")
	bootstrapVPSCmd.Flags().StringVar(&bootstrapIdentity, "identity", "", "SSH private key path")
	bootstrapVPSCmd.Flags().StringVar(&bootstrapDeployUser, "deploy-user", "deploy", "deploy user to create/configure")
	bootstrapVPSCmd.Flags().StringVar(&bootstrapEmail, "email", "", "Email for Caddy ACME account in the default API config")
	bootstrapVPSCmd.Flags().BoolVar(&bootstrapPrint, "print", false, "print the bootstrap script instead of running it")
	bootstrapCmd.AddCommand(bootstrapLocalCmd, bootstrapVPSCmd)
	rootCmd.AddCommand(bootstrapCmd)
}
