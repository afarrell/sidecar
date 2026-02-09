package plugin

import (
	"log/slog"

	"github.com/marcus/sidecar/internal/adapter"
	"github.com/marcus/sidecar/internal/config"
	"github.com/marcus/sidecar/internal/event"
	"github.com/marcus/sidecar/internal/remote"
)

// BindingRegistrar allows plugins to register key bindings dynamically.
// This is implemented by keymap.Registry.
type BindingRegistrar interface {
	RegisterPluginBinding(key, command, context string)
}

// Context provides shared resources to plugins during initialization.
type Context struct {
	WorkDir     string // Actual working directory (worktree path for linked worktrees)
	ProjectRoot string // Main repo root for shared state (same as WorkDir for non-worktrees)
	ConfigDir   string
	Config    *config.Config
	Adapters  map[string]adapter.Adapter
	EventBus  *event.Dispatcher
	Logger    *slog.Logger
	Keymap    BindingRegistrar // For plugins to register dynamic bindings
	Epoch     uint64           // Incremented on project switch to invalidate stale async messages
	Executor  remote.Executor  // Command executor (local or SSH); nil defaults to local
}

// GetExecutor returns the context's Executor, defaulting to LocalExecutor if nil.
func (c *Context) GetExecutor() remote.Executor {
	if c.Executor != nil {
		return c.Executor
	}
	return remote.NewLocalExecutor()
}
