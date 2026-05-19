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
			reporter := newReporter(global)
			defer reporter.Close()
			reporter.Start("Docker ps")
			err = workflow.New(reporter).DockerPS(cmd.Context(), file, server, all)
			if err != nil {
				return reporter.Failed(err)
			}
			reporter.Success("Done")
			return nil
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
			reporter := newReporter(global)
			defer reporter.Close()
			reporter.Start("Docker images")
			err = workflow.New(reporter).DockerImages(cmd.Context(), file, server)
			if err != nil {
				return reporter.Failed(err)
			}
			reporter.Success("Done")
			return nil
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "limit command to one server")
	return cmd
}
