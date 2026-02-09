package tty

import (
	"testing"

	"github.com/marcus/sidecar/internal/remote"
)

func TestSendKeyToTmuxWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	_ = SendKeyToTmuxWithExec(mock, "test-session", "Enter")

	last := mock.LastCommand()
	if last == nil {
		t.Fatal("expected command to be recorded")
	}
	if last.Name != "tmux" {
		t.Errorf("got name %q, want tmux", last.Name)
	}
	expected := []string{"send-keys", "-t", "test-session", "Enter"}
	if len(last.Args) != len(expected) {
		t.Fatalf("got %d args, want %d", len(last.Args), len(expected))
	}
	for i, arg := range expected {
		if last.Args[i] != arg {
			t.Errorf("arg[%d] = %q, want %q", i, last.Args[i], arg)
		}
	}
}

func TestSendLiteralToTmuxWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	_ = SendLiteralToTmuxWithExec(mock, "test-session", "hello world")

	last := mock.LastCommand()
	if last == nil {
		t.Fatal("expected command to be recorded")
	}
	expected := []string{"send-keys", "-l", "-t", "test-session", "hello world"}
	if len(last.Args) != len(expected) {
		t.Fatalf("got %d args, want %d", len(last.Args), len(expected))
	}
	for i, arg := range expected {
		if last.Args[i] != arg {
			t.Errorf("arg[%d] = %q, want %q", i, last.Args[i], arg)
		}
	}
}

func TestCapturePaneOutputWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	mock.RunOutput = []byte("captured output")
	_, _ = CapturePaneOutputWithExec(mock, "test-pane", 100)

	last := mock.LastCommand()
	if last == nil {
		t.Fatal("expected command to be recorded")
	}
	if last.Name != "tmux" {
		t.Errorf("got name %q, want tmux", last.Name)
	}
	expected := []string{"capture-pane", "-p", "-e", "-t", "test-pane", "-S", "-100"}
	if len(last.Args) != len(expected) {
		t.Fatalf("got %d args, want %d: %v", len(last.Args), len(expected), last.Args)
	}
	for i, arg := range expected {
		if last.Args[i] != arg {
			t.Errorf("arg[%d] = %q, want %q", i, last.Args[i], arg)
		}
	}
}

func TestCapturePaneOutputWithExec_NoScrollback(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	_, _ = CapturePaneOutputWithExec(mock, "test-pane", 0)

	last := mock.LastCommand()
	if last == nil {
		t.Fatal("expected command to be recorded")
	}
	expected := []string{"capture-pane", "-p", "-e", "-t", "test-pane"}
	if len(last.Args) != len(expected) {
		t.Fatalf("got %d args, want %d: %v", len(last.Args), len(expected), last.Args)
	}
}

func TestResizeTmuxPaneWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	ResizeTmuxPaneWithExec(mock, "test-pane", 80, 24)

	if len(mock.Commands) == 0 {
		t.Fatal("expected at least one command")
	}
	first := mock.Commands[0]
	if first.Name != "tmux" {
		t.Errorf("got name %q, want tmux", first.Name)
	}
	// First attempt should be resize-window
	if first.Args[0] != "resize-window" {
		t.Errorf("got %q, want resize-window", first.Args[0])
	}
}

func TestResizeTmuxPaneWithExec_SkipsInvalidDimensions(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	ResizeTmuxPaneWithExec(mock, "test-pane", 0, 0)

	if len(mock.Commands) != 0 {
		t.Errorf("expected no commands for zero dimensions, got %d", len(mock.Commands))
	}
}

func TestSetWindowSizeManualWithExec(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	SetWindowSizeManualWithExec(mock, "test-session")

	last := mock.LastCommand()
	if last == nil {
		t.Fatal("expected command to be recorded")
	}
	expected := []string{"set-option", "-t", "test-session", "window-size", "manual"}
	if len(last.Args) != len(expected) {
		t.Fatalf("got %d args, want %d", len(last.Args), len(expected))
	}
	for i, arg := range expected {
		if last.Args[i] != arg {
			t.Errorf("arg[%d] = %q, want %q", i, last.Args[i], arg)
		}
	}
}

func TestQueryPaneSizeWithExec_EmptyTarget(t *testing.T) {
	mock := remote.NewMockExecutor(false)
	_, _, ok := QueryPaneSizeWithExec(mock, "")
	if ok {
		t.Error("expected ok=false for empty target")
	}
	if len(mock.Commands) != 0 {
		t.Error("expected no commands for empty target")
	}
}
