---
sidebar_position: 8
title: FAQ
---

# Frequently Asked Questions

## Why does Sidecar require tmux for workspaces?

The Workspace plugin uses tmux to provide:
- **Real-time output preview** - Continuously polls shell output to display in the preview pane
- **Interactive mode** - Send input to workspace shells without manual attachment
- **Multi-session management** - Track and control multiple workspaces simultaneously

These features require tmux's CLI scriptability (`capture-pane`, `send-keys`, `display-message`).

### Can I use Zellij or other multiplexers?

Yes! You can use Zellij, Wezterm, or any multiplexer for your own terminal work. Sidecar only uses tmux internally for workspace automation. Other Sidecar plugins (Git Status, File Browser, TD Monitor, Conversations) don't require tmux at all.

### Why not support Zellij?

Zellij is designed for interactive use and doesn't provide CLI commands to:
- Capture output from arbitrary panes
- Send input to specific sessions from external processes
- Query pane dimensions or cursor position

These are fundamental to Sidecar's polling-based workspace architecture. tmux's design for CLI scriptability with stable session/pane IDs and rich introspection capabilities makes it ideally suited for Sidecar's use case.

## How do I install tmux?

**macOS:**
```bash
brew install tmux
```

**Ubuntu/Debian:**
```bash
apt install tmux
```

**Fedora:**
```bash
dnf install tmux
```

After installing, restart Sidecar to enable workspace features.

## Can I customize tmux for use with Sidecar?

Yes! Sidecar works with your existing tmux configuration (`~/.tmux.conf`). The workspace plugin uses standard tmux commands, so your custom key bindings, themes, and settings will work normally.

If you want to customize tmux specifically for Sidecar sessions, you can detect the session name in your config:

```bash
if-shell 'test "$(tmux display-message -p '#S' | grep -c sidecar)" -eq 1' \
  'set -g status-bg blue'
```

This example changes the status bar color for Sidecar-managed sessions (which have names like `sidecar-ws-*` or `sidecar-sh-*`).

## Do other plugins require tmux?

No. Only the Workspace plugin requires tmux. The following plugins work without tmux:
- **Git Status** - View diffs, stage files, commit changes
- **File Browser** - Navigate files with syntax-highlighted preview
- **TD Monitor** - Track tasks and activity logs
- **Conversations** - Browse AI agent session history

You can use Sidecar for all of these features even if tmux is not installed.
