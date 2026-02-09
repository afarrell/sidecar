package remote

import "testing"

func TestShellQuote(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty string", "", "''"},
		{"simple word", "hello", "'hello'"},
		{"string with spaces", "hello world", "'hello world'"},
		{"string with single quotes", "it's", "'it'\\''s'"},
		{"string with backticks", "echo `whoami`", "'echo `whoami`'"},
		{"string with dollar sign", "$HOME/bin", "'$HOME/bin'"},
		{"string with newline", "line1\nline2", "'line1\nline2'"},
		{"string with double quotes", `say "hi"`, `'say "hi"'`},
		{"string with multiple single quotes", "a'b'c", "'a'\\''b'\\''c'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShellQuote(tt.input)
			if got != tt.expected {
				t.Errorf("ShellQuote(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestShellJoin(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{"single arg", []string{"ls"}, "'ls'"},
		{"multiple args", []string{"git", "commit", "-m", "hello world"}, "'git' 'commit' '-m' 'hello world'"},
		{"empty args", []string{}, ""},
		{"args with special chars", []string{"echo", "$HOME", "it's"}, "'echo' '$HOME' 'it'\\''s'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShellJoin(tt.args...)
			if got != tt.expected {
				t.Errorf("ShellJoin(%v) = %q, want %q", tt.args, got, tt.expected)
			}
		})
	}
}
