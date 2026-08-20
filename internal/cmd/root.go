package cmd

import (
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

type globalFlags struct {
	ConfigPath string
}

func NewRootCmd(version string) *cobra.Command {
	flags := new(globalFlags)

	root := &cobra.Command{
		Use:           "cadock",
		Short:         "Caddy-native Docker deployments for servers",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
	}

	root.PersistentFlags().StringVarP(&flags.ConfigPath, "config", "c", "deploy.yaml", "path to config file")

	addGroupCommand(root, "Commands:",
		newInitCmd(flags),
		newBootstrapCmd(flags),
		newConfigCmd(flags),
		newSecretCmd(flags),
		newRecipientCmd(flags),
		newDeployCmd(flags),
		newUndeployCmd(flags),
	)

	groupID := addGroupCommand(root, "Utilities:",
		newCaddyCmd(flags),
		newTunnelCmd(flags),
		newHashCmd(flags),
	)
	root.SetHelpCommandGroupID(groupID)
	root.SetCompletionCommandGroupID(groupID)

	root.SetUsageTemplate(defaultUsageTemplate())
	root.UsageTemplate()

	return root
}

func addGroupCommand(root *cobra.Command, groupTitle string, cmds ...*cobra.Command) string {
	groupID := groupTitle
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

func defaultUsageTemplate() string {
	cobra.AddTemplateFunc("styleFn", func(v any) string {
		return ui.Theme.Pending.Render(fmt.Sprint(v))
	})

	return `{{styleFn "Usage:"}}{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

{{styleFn "Aliases:"}}
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

{{styleFn "Examples:"}}
  {{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

{{styleFn "Available Commands:"}}{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{styleFn .Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

{{styleFn "Additional Commands:"}}{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

{{styleFn "Flags:"}}
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

{{styleFn "Global Flags:"}}
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

{{styleFn "Additional help topics:"}}{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`
}
