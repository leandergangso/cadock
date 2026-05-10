package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

type globalFlags struct {
	ConfigFile string
	Verbose    bool
	NoColor    bool
	Yes        bool
}

// NewRootCmd creates the root Cadock command.
func NewRootCmd() *cobra.Command {
	flags := new(globalFlags)

	root := &cobra.Command{
		Use:           "cadock",
		Short:         "Caddy-native Docker deployments for VPS servers",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	//root.Flags().BoolVarP(nil, "version", "V", false, "Show current version")

	root.PersistentFlags().StringVarP(&flags.ConfigFile, "config-file", "c", "deploy.yaml", "path to config file")
	root.PersistentFlags().BoolVarP(&flags.Verbose, "verbose", "v", false, "detailed logging")
	root.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "disable styled output")

	addCommand(root, "Project",
		newInitCmd(flags),
		newConfigCmd(flags),
		newSecretCmd(flags),
	)
	addCommand(root, "Operations",
		newDeployCmd(flags),
		newBootstrapCmd(flags),
		//&cobra.Command{Use: "rollback", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "status", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "accessory", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "start", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "stop", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "restart", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "remove", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "logs", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "details", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
	)
	groupID := addCommand(root, "CLI",
		newDemoCmd(flags), // DEL:
		//&cobra.Command{Use: "version", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "update", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "caddy", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "docker", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
	)

	root.SetHelpCommandGroupID(groupID)
	root.SetCompletionCommandGroupID(groupID)

	return root
}

func addCommand(root *cobra.Command, groupTitle string, cmds ...*cobra.Command) string {
	groupID := strings.TrimSpace(groupTitle)
	groupID = strings.ToLower(groupID)
	groupID = strings.ReplaceAll(groupID, " ", "_")
	if !root.ContainsGroup(groupID) {
		root.AddGroup(&cobra.Group{ID: groupID, Title: groupTitle})
	}
	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		cmd.GroupID = groupID
		root.AddCommand(cmd)
	}
	return groupID
}
