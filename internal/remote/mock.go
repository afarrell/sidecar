package remote

import (
	"os/exec"
	"sync"
)

// RecordedCommand stores the details of a command that was created.
type RecordedCommand struct {
	Name string
	Args []string
	Dir  string
}

// MockExecutor records commands without executing them.
// Use in tests to verify correct command construction.
type MockExecutor struct {
	Commands  []RecordedCommand
	remote    bool
	mu        sync.Mutex
	// RunOutput is returned by Cmd.Output() calls. Set before test execution.
	RunOutput []byte
	// RunError is returned by Cmd.Run()/Output() calls.
	RunError error
}

// NewMockExecutor creates a new MockExecutor.
func NewMockExecutor(isRemote bool) *MockExecutor {
	return &MockExecutor{remote: isRemote}
}

func (m *MockExecutor) Command(name string, args ...string) *Cmd {
	return &Cmd{
		name: name,
		args: args,
		build: func(name string, args []string, dir string) *exec.Cmd {
			m.mu.Lock()
			m.Commands = append(m.Commands, RecordedCommand{
				Name: name,
				Args: args,
				Dir:  dir,
			})
			m.mu.Unlock()
			if m.RunError != nil {
				return exec.Command("false")
			}
			if m.RunOutput != nil {
				return exec.Command("printf", "%s", string(m.RunOutput))
			}
			return exec.Command("true")
		},
	}
}

func (m *MockExecutor) CommandInDir(dir string, name string, args ...string) *Cmd {
	c := m.Command(name, args...)
	c.SetDir(dir)
	return c
}

func (m *MockExecutor) IsRemote() bool {
	return m.remote
}

// LastCommand returns the most recently recorded command.
func (m *MockExecutor) LastCommand() *RecordedCommand {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.Commands) == 0 {
		return nil
	}
	return &m.Commands[len(m.Commands)-1]
}

// Reset clears all recorded commands.
func (m *MockExecutor) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Commands = nil
}
