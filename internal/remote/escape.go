package remote

import (
	"strings"
)

// ShellQuote returns a shell-safe single-quoted string.
// Handles the tricky case of single quotes inside single-quoted strings.
func ShellQuote(s string) string {
	if s == "" {
		return "''"
	}
	// Replace each ' with '\'' (end quote, escaped quote, start quote)
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// ShellJoin joins arguments into a single shell-safe command string.
func ShellJoin(args ...string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = ShellQuote(arg)
	}
	return strings.Join(quoted, " ")
}
