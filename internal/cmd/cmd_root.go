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
	NoInput    bool
}

func NewRootCmd() *cobra.Command {
	flags := new(globalFlags)

	root := &cobra.Command{
		Use:           "cadock",
		Short:         "Caddy-native Docker deployments for VPS servers",
		Version:       version.String(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVarP(&flags.ConfigPath, "config", "c", "deploy.yaml", "path to config file")
	root.PersistentFlags().BoolVarP(&flags.Verbose, "verbose", "v", false, "detailed logging")
	root.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "disable styled output")
	root.PersistentFlags().BoolVar(&flags.NoInput, "no-input", false, "disable interactive prompts")

	addGroupCommand(root, "Commands:",
		newInitCmd(flags),
		newConfigCmd(flags),
		newSecretCmd(flags),
		newRecipientCmd(flags),
		newVpsCmd(flags),
		newDeployCmd(flags),
		newRollbackCmd(flags),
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

	groupID := addGroupCommand(root, "Utilities:",
		newVersionCmd(flags),
		//&cobra.Command{Use: "update", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "caddy", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
		//&cobra.Command{Use: "docker", Short: "...", Run: func(cmd *cobra.Command, args []string) {}},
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
