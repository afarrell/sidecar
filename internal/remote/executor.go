package remote

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Executor abstracts command execution for local vs remote.
type Executor interface {
	// Command creates a new Cmd for the given program and args.
	Command(name string, args ...string) *Cmd
	// CommandInDir creates a Cmd that runs in the specified directory.
	CommandInDir(dir string, name string, args ...string) *Cmd
	// IsRemote returns true if commands execute on a remote host.
	IsRemote() bool
}

// Cmd wraps command execution with lazy building.
// For local execution, it wraps exec.Command directly.
// For SSH, it constructs the SSH command at execution time.
type Cmd struct {
	name  string
	args  []string
	dir   string
	env   []string
	stdin io.Reader
	build func(name string, args []string, dir string) *exec.Cmd
}

// SetDir sets the working directory for the command.
func (c *Cmd) SetDir(dir string) {
	c.dir = dir
}

// SetEnv sets environment variables for the command.
func (c *Cmd) SetEnv(env []string) {
	c.env = env
}

// SetStdin sets the stdin reader for the command.
func (c *Cmd) SetStdin(r io.Reader) {
	c.stdin = r
}

// Run executes the command and waits for it to complete.
func (c *Cmd) Run() error {
	cmd := c.build(c.name, c.args, c.dir)
	if c.env != nil {
		cmd.Env = append(cmd.Environ(), c.env...)
	}
	if c.stdin != nil {
		cmd.Stdin = c.stdin
	}
	return cmd.Run()
}

// Output executes the command and returns its stdout.
func (c *Cmd) Output() ([]byte, error) {
	cmd := c.build(c.name, c.args, c.dir)
	if c.env != nil {
		cmd.Env = append(cmd.Environ(), c.env...)
	}
	if c.stdin != nil {
		cmd.Stdin = c.stdin
	}
	return cmd.Output()
}

// CombinedOutput executes the command and returns combined stdout+stderr.
func (c *Cmd) CombinedOutput() ([]byte, error) {
	cmd := c.build(c.name, c.args, c.dir)
	if c.env != nil {
		cmd.Env = append(cmd.Environ(), c.env...)
	}
	if c.stdin != nil {
		cmd.Stdin = c.stdin
	}
	return cmd.CombinedOutput()
}

// String returns a human-readable representation of the command.
func (c *Cmd) String() string {
	parts := []string{c.name}
	parts = append(parts, c.args...)
	if c.dir != "" {
		return fmt.Sprintf("(in %s) %s", c.dir, strings.Join(parts, " "))
	}
	return strings.Join(parts, " ")
}

// --- LocalExecutor ---

// LocalExecutor runs commands on the local machine.
type LocalExecutor struct{}

// NewLocalExecutor creates a new LocalExecutor.
func NewLocalExecutor() *LocalExecutor {
	return &LocalExecutor{}
}

func (l *LocalExecutor) Command(name string, args ...string) *Cmd {
	return &Cmd{
		name: name,
		args: args,
		build: func(name string, args []string, dir string) *exec.Cmd {
			cmd := exec.Command(name, args...)
			if dir != "" {
				cmd.Dir = dir
			}
			return cmd
		},
	}
}

func (l *LocalExecutor) CommandInDir(dir string, name string, args ...string) *Cmd {
	c := l.Command(name, args...)
	c.SetDir(dir)
	return c
}

func (l *LocalExecutor) IsRemote() bool {
	return false
}

// --- SSHExecutor ---

// SSHExecutor runs commands on a remote host via SSH.
type SSHExecutor struct {
	Host        string
	User        string
	Port        int
	ControlPath string // ControlMaster socket path
}

// NewSSHExecutor creates a new SSHExecutor.
func NewSSHExecutor(host, user string, port int) *SSHExecutor {
	if port == 0 {
		port = 22
	}
	return &SSHExecutor{
		Host:        host,
		User:        user,
		Port:        port,
		ControlPath: "~/.ssh/sidecar-%r@%h:%p",
	}
}

func (s *SSHExecutor) sshTarget() string {
	if s.User != "" {
		return s.User + "@" + s.Host
	}
	return s.Host
}

func (s *SSHExecutor) baseArgs() []string {
	return []string{
		"-o", "ControlMaster=auto",
		"-o", fmt.Sprintf("ControlPath=%s", s.ControlPath),
		"-o", "ControlPersist=60",
		"-p", fmt.Sprintf("%d", s.Port),
	}
}

func (s *SSHExecutor) Command(name string, args ...string) *Cmd {
	return &Cmd{
		name: name,
		args: args,
		build: func(name string, args []string, dir string) *exec.Cmd {
			remoteCmd := ShellJoin(append([]string{name}, args...)...)
			if dir != "" {
				remoteCmd = fmt.Sprintf("cd %s && %s", ShellQuote(dir), remoteCmd)
			}
			sshArgs := s.baseArgs()
			sshArgs = append(sshArgs, s.sshTarget(), remoteCmd)
			return exec.Command("ssh", sshArgs...)
		},
	}
}

func (s *SSHExecutor) CommandInDir(dir string, name string, args ...string) *Cmd {
	c := s.Command(name, args...)
	c.SetDir(dir)
	return c
}

func (s *SSHExecutor) IsRemote() bool {
	return true
}

// SSHArgs returns the base SSH arguments for external use (e.g., mosh, raw ssh).
func (s *SSHExecutor) SSHArgs() []string {
	return s.baseArgs()
}
