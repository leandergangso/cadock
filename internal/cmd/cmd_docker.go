package cmd

import (
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newDockerCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "docker",
		Short: "Inspect remote Docker",
	}
	cmd.AddCommand(
		newDockerPSCmd(global),
		newDockerImagesCmd(global),
	)
	return cmd
}

func newDockerPSCmd(global *globalFlags) *cobra.Command {
	var server string
	var all bool
	cmd := &cobra.Command{
		Use:   "ps",
		Short: "Show remote containers",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(newReporter(global)).DockerPS(cmd.Context(), file, server, all)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	cmd.Flags().BoolVarP(&all, "all", "a", false, "show all containers")
	return cmd
}

func newDockerImagesCmd(global *globalFlags) *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "images",
		Short: "Show remote images",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return workflow.New(newReporter(global)).DockerImages(cmd.Context(), file, server)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}
