package tty

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/marcus/sidecar/internal/remote"
)

// SendKeyToTmuxWithExec sends a key to a tmux pane using the given executor.
func SendKeyToTmuxWithExec(exec remote.Executor, sessionName, key string) error {
	cmd := exec.Command("tmux", "send-keys", "-t", sessionName, key)
	return cmd.Run()
}

// SendLiteralToTmuxWithExec sends literal text to a tmux pane using the given executor.
func SendLiteralToTmuxWithExec(exec remote.Executor, sessionName, text string) error {
	cmd := exec.Command("tmux", "send-keys", "-l", "-t", sessionName, text)
	return cmd.Run()
}

// ResizeTmuxPaneWithExec resizes a tmux window/pane using the given executor.
func ResizeTmuxPaneWithExec(exec remote.Executor, paneID string, width, height int) {
	if width <= 0 && height <= 0 {
		return
	}

	args := []string{"resize-window", "-t", paneID}
	if width > 0 {
		args = append(args, "-x", strconv.Itoa(width))
	}
	if height > 0 {
		args = append(args, "-y", strconv.Itoa(height))
	}
	cmd := exec.Command("tmux", args...)
	if err := cmd.Run(); err == nil {
		return
	}

	// Fallback for older tmux or attached clients that reject resize-window.
	args = []string{"resize-pane", "-t", paneID}
	if width > 0 {
		args = append(args, "-x", strconv.Itoa(width))
	}
	if height > 0 {
		args = append(args, "-y", strconv.Itoa(height))
	}
	_ = exec.Command("tmux", args...).Run()
}

// SetWindowSizeManualWithExec sets tmux window-size to "manual" using the given executor.
func SetWindowSizeManualWithExec(exec remote.Executor, sessionName string) {
	_ = exec.Command("tmux", "set-option", "-t", sessionName, "window-size", "manual").Run()
}

// QueryPaneSizeWithExec queries pane size using the given executor.
func QueryPaneSizeWithExec(exec remote.Executor, target string) (width, height int, ok bool) {
	if target == "" {
		return 0, 0, false
	}

	cmd := exec.Command("tmux", "display-message", "-t", target, "-p", "#{pane_width},#{pane_height}")
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, false
	}

	parts := strings.Split(strings.TrimSpace(string(output)), ",")
	if len(parts) < 2 {
		return 0, 0, false
	}

	width, _ = strconv.Atoi(parts[0])
	height, _ = strconv.Atoi(parts[1])
	return width, height, true
}

// CapturePaneOutputWithExec captures tmux pane output using the given executor.
func CapturePaneOutputWithExec(exec remote.Executor, target string, scrollback int) (string, error) {
	args := []string{"capture-pane", "-p", "-e", "-t", target}
	if scrollback > 0 {
		args = append(args, "-S", fmt.Sprintf("-%d", scrollback))
	}
	cmd := exec.Command("tmux", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// SendSGRMouseWithExec sends an SGR mouse event using the given executor.
func SendSGRMouseWithExec(exec remote.Executor, sessionName string, button, col, row int, release bool) error {
	if col <= 0 || row <= 0 {
		return nil
	}
	suffix := "M"
	if release {
		suffix = "m"
	}
	seq := fmt.Sprintf("\x1b[<%d;%d;%d%s", button, col, row, suffix)
	return SendLiteralToTmuxWithExec(exec, sessionName, seq)
}
