package run

import "strings"

// ShellQuote returns a single-quoted POSIX shell string.
func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}

	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// ShellIdentifier keeps only characters valid in shell variable names.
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
