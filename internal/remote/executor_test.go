package remote

import (
	"strings"
	"testing"
)

func TestLocalExecutor_Command(t *testing.T) {
	exec := NewLocalExecutor()
	cmd := exec.Command("echo", "hello")

	if cmd.name != "echo" {
		t.Errorf("expected name 'echo', got %q", cmd.name)
	}
	if len(cmd.args) != 1 || cmd.args[0] != "hello" {
		t.Errorf("expected args [hello], got %v", cmd.args)
	}

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "hello" {
		t.Errorf("expected output 'hello', got %q", got)
	}
}

func TestLocalExecutor_CommandInDir(t *testing.T) {
	exec := NewLocalExecutor()
	cmd := exec.CommandInDir("/tmp", "pwd")

	if cmd.dir != "/tmp" {
		t.Errorf("expected dir '/tmp', got %q", cmd.dir)
	}

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// On macOS /tmp is a symlink to /private/tmp
	got := strings.TrimSpace(string(out))
	if got != "/tmp" && got != "/private/tmp" {
		t.Errorf("expected output '/tmp' or '/private/tmp', got %q", got)
	}
}

func TestLocalExecutor_IsRemote(t *testing.T) {
	exec := NewLocalExecutor()
	if exec.IsRemote() {
		t.Error("LocalExecutor.IsRemote() should return false")
	}
}

func TestSSHExecutor_Command(t *testing.T) {
	exec := NewSSHExecutor("example.com", "deploy", 22)
	cmd := exec.Command("ls", "-la", "/opt")

	// Verify the build function produces correct SSH args
	built := cmd.build(cmd.name, cmd.args, cmd.dir)
	args := built.Args // includes "ssh" as Args[0]

	// Should start with ssh
	if args[0] != "ssh" {
		t.Errorf("expected ssh command, got %q", args[0])
	}

	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "ControlMaster=auto") {
		t.Error("missing ControlMaster=auto in SSH args")
	}
	if !strings.Contains(joined, "ControlPersist=60") {
		t.Error("missing ControlPersist=60 in SSH args")
	}
	if !strings.Contains(joined, "deploy@example.com") {
		t.Error("missing user@host in SSH args")
	}
	// The remote command should be shell-quoted
	if !strings.Contains(joined, "'ls'") {
		t.Error("remote command should contain shell-quoted 'ls'")
	}
}

func TestSSHExecutor_CommandInDir(t *testing.T) {
	exec := NewSSHExecutor("example.com", "deploy", 22)
	cmd := exec.CommandInDir("/opt/app", "make", "build")

	built := cmd.build(cmd.name, cmd.args, cmd.dir)
	joined := strings.Join(built.Args, " ")

	// Should contain cd to the directory
	if !strings.Contains(joined, "cd '/opt/app'") {
		t.Errorf("expected 'cd /opt/app' in command, got %q", joined)
	}
}

func TestSSHExecutor_NoUser(t *testing.T) {
	exec := NewSSHExecutor("example.com", "", 22)
	cmd := exec.Command("hostname")

	built := cmd.build(cmd.name, cmd.args, cmd.dir)
	joined := strings.Join(built.Args, " ")

	// Should have bare host without @
	if strings.Contains(joined, "@example.com") {
		t.Error("should not have @ prefix when user is empty")
	}
	if !strings.Contains(joined, "example.com") {
		t.Error("should contain hostname")
	}
}

func TestSSHExecutor_IsRemote(t *testing.T) {
	exec := NewSSHExecutor("example.com", "", 22)
	if !exec.IsRemote() {
		t.Error("SSHExecutor.IsRemote() should return true")
	}
}

func TestSSHExecutor_DefaultPort(t *testing.T) {
	exec := NewSSHExecutor("example.com", "", 0)
	if exec.Port != 22 {
		t.Errorf("expected default port 22, got %d", exec.Port)
	}
}

func TestCmd_SetDir(t *testing.T) {
	exec := NewLocalExecutor()
	cmd := exec.Command("ls")
	cmd.SetDir("/tmp")
	if cmd.dir != "/tmp" {
		t.Errorf("expected dir '/tmp', got %q", cmd.dir)
	}
}

func TestCmd_String(t *testing.T) {
	exec := NewLocalExecutor()

	cmd := exec.Command("git", "status")
	if got := cmd.String(); got != "git status" {
		t.Errorf("expected 'git status', got %q", got)
	}

	cmd2 := exec.CommandInDir("/repo", "git", "status")
	if got := cmd2.String(); got != "(in /repo) git status" {
		t.Errorf("expected '(in /repo) git status', got %q", got)
	}
}

func TestSSHExecutor_SSHArgs(t *testing.T) {
	exec := NewSSHExecutor("example.com", "user", 2222)
	args := exec.SSHArgs()

	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "-p 2222") {
		t.Errorf("expected port 2222 in SSH args, got %q", joined)
	}
	if !strings.Contains(joined, "ControlMaster=auto") {
		t.Error("missing ControlMaster in SSHArgs output")
	}
}
