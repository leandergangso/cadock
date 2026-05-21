package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

type globalFlags struct {
	ConfigPath string
}

func NewRootCmd() *cobra.Command {
	flags := new(globalFlags)

	root := &cobra.Command{
		Use:           "cadock",
		Short:         "Caddy-native Docker deployments for servers",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVarP(&flags.ConfigPath, "config", "c", "deploy.yaml", "path to config file")

	addGroupCommand(root, "Commands:",
		newInitCmd(flags),
		newConfigCmd(flags),
		newSecretCmd(flags),
		newRecipientCmd(flags),
		newDeployCmd(flags),
		newRollbackCmd(flags),
		newStatusCmd(flags),
		newLogsCmd(flags),
	)
	groupID := addGroupCommand(root, "Utilities:",
		newHardenCmd(flags),
		newTunnelCmd(flags),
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
