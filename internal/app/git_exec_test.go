package app

import (
	"testing"

	"github.com/marcus/sidecar/internal/remote"
)

func TestGetWorktreesWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	// With no output configured, the mock returns "true" which gives empty output
	result := GetWorktreesWithExec(mock, "/tmp/test")

	// Should have recorded at least the git rev-parse command
	if len(mock.Commands) == 0 {
		t.Fatal("expected commands to be recorded")
	}
	first := mock.Commands[0]
	if first.Name != "git" {
		t.Errorf("got name %q, want git", first.Name)
	}
	if first.Args[0] != "rev-parse" {
		t.Errorf("got arg %q, want rev-parse", first.Args[0])
	}
	if first.Dir != "/tmp/test" {
		t.Errorf("got dir %q, want /tmp/test", first.Dir)
	}

	// Result should be nil since mock returns empty output
	if result != nil {
		t.Errorf("expected nil worktrees from mock, got %v", result)
	}
}

func TestGetRepoNameWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	result := GetRepoNameWithExec(mock, "/home/user/Projects/my-repo")

	// Should record git commands
	if len(mock.Commands) == 0 {
		t.Fatal("expected commands to be recorded")
	}

	// Fallback to directory name since mock has no real git output
	if result != "my-repo" {
		t.Errorf("got %q, want my-repo", result)
	}
}

func TestGetRepoNameWithExec_CommandArgs(t *testing.T) {
	mock := remote.NewMockExecutor(true) // remote executor
	_ = GetRepoNameWithExec(mock, "~/Projects/my-repo")

	if len(mock.Commands) < 1 {
		t.Fatal("expected at least one command")
	}

	first := mock.Commands[0]
	if first.Name != "git" {
		t.Errorf("got name %q, want git", first.Name)
	}
	if first.Dir != "~/Projects/my-repo" {
		t.Errorf("got dir %q, want ~/Projects/my-repo", first.Dir)
	}
}

func TestWorktreeExistsWithExec_Remote(t *testing.T) {
	mock := remote.NewMockExecutor(true) // remote
	result := WorktreeExistsWithExec(mock, "/remote/path/worktree")

	if len(mock.Commands) != 1 {
		t.Fatalf("expected 1 command, got %d", len(mock.Commands))
	}

	cmd := mock.Commands[0]
	if cmd.Name != "test" {
		t.Errorf("got name %q, want test", cmd.Name)
	}
	// Should use test -d path -a -e path/.git
	expectedArgs := []string{"-d", "/remote/path/worktree", "-a", "-e", "/remote/path/worktree/.git"}
	if len(cmd.Args) != len(expectedArgs) {
		t.Fatalf("got %d args %v, want %d", len(cmd.Args), cmd.Args, len(expectedArgs))
	}
	for i, arg := range expectedArgs {
		if cmd.Args[i] != arg {
			t.Errorf("arg[%d] = %q, want %q", i, cmd.Args[i], arg)
		}
	}

	// Mock returns success (true command), so result should be true
	if !result {
		t.Error("expected true for remote worktree exists check")
	}
}

func TestWorktreeExistsWithExec_Local(t *testing.T) {
	mock := remote.NewMockExecutor(false) // local
	// For local, should use os.Stat, not executor
	result := WorktreeExistsWithExec(mock, "/nonexistent/path")

	// Should not record any commands (uses os.Stat locally)
	if len(mock.Commands) != 0 {
		t.Errorf("expected no commands for local check, got %d", len(mock.Commands))
	}
	if result {
		t.Error("expected false for nonexistent path")
	}
}
