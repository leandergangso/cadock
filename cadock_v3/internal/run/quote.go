package run

import "strings"

// ShellQuote returns a single-quoted shell literal.
func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}

	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// ShellIdentifier returns a safe shell variable name from input.
func ShellIdentifier(value string) string {
	var builder strings.Builder

	for index, item := range value {
		valid := item == '_' ||
			(item >= 'A' && item <= 'Z') ||
			(item >= 'a' && item <= 'z') ||
			(index > 0 && item >= '0' && item <= '9')

		if valid {
			builder.WriteRune(item)
		}
	}

	if builder.Len() == 0 {
		return "INVALID_ENV_KEY"
	}

	return builder.String()
}
