package run

import "strings"

// BuildScript wraps a user script with safe shell defaults, environment, and working directory.
func BuildScript(command Command) string {
	var builder strings.Builder

	builder.WriteString("set -euo pipefail\n")

	for key, value := range command.Env {
		builder.WriteString("export ")
		builder.WriteString(ShellIdentifier(key))
		builder.WriteString("=")
		builder.WriteString(ShellQuote(value))
		builder.WriteString("\n")
	}

	if command.WorkingDir != "" {
		builder.WriteString("cd ")
		builder.WriteString(ShellQuote(command.WorkingDir))
		builder.WriteString("\n")
	}

	builder.WriteString(command.Script)
	builder.WriteString("\n")

	return builder.String()
}
