package cmd

import (
	"strings"

	"github.com/leandergangso/cadock/internal/version"
	"github.com/spf13/cobra"
)

type globalFlags struct {
	ConfigPath string
	Verbose    bool
	NoColor    bool
}

func NewRootCmd() *cobra.Command {
	flags := new(globalFlags)

	root := &cobra.Command{
		Use:           "cadock",
		Short:         "Caddy-native Docker deployments for servers",
		Version:       version.String(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVarP(&flags.ConfigPath, "config", "c", "deploy.yaml", "path to config file")
	root.PersistentFlags().BoolVarP(&flags.Verbose, "verbose", "v", false, "show detailed logging")
	root.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "disable colored output")

	addGroupCommand(root, "Commands:",
		newInitCmd(flags),
		newConfigCmd(flags),
		newSecretCmd(flags),
		newRecipientCmd(flags),
		newServerCmd(flags),
		newDeployCmd(flags),
		newRollbackCmd(flags),
		newStatusCmd(flags),
		newLogsCmd(flags),
		newStartCmd(flags),
		newStopCmd(flags),
		newRestartCmd(flags),
		newRemoveCmd(flags),
		newAccessoryCmd(flags),
	)

	groupID := addGroupCommand(root, "Utilities:",
		newVersionCmd(flags),
		newCaddyCmd(flags),
		newDockerCmd(flags),
		//&cobra.Command{Use: "update", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
	)
	root.SetHelpCommandGroupID(groupID)
	root.SetCompletionCommandGroupID(groupID)

	root.SetUsageTemplate(defaultUsageTemplate())

	return root
}

func addGroupCommand(root *cobra.Command, groupTitle string, cmds ...*cobra.Command) string {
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
