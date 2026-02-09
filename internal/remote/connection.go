package remote

import (
	"fmt"
	"os/exec"
	"sync"
)

// Pool manages SSH ControlMaster connections.
type Pool struct {
	host        string
	user        string
	port        int
	controlPath string
	warmedUp    bool
	mu          sync.Mutex
}

// NewPool creates a new SSH connection pool.
func NewPool(host, user string, port int) *Pool {
	if port == 0 {
		port = 22
	}
	return &Pool{
		host:        host,
		user:        user,
		port:        port,
		controlPath: "~/.ssh/sidecar-%r@%h:%p",
	}
}

func (p *Pool) sshTarget() string {
	if p.user != "" {
		return p.user + "@" + p.host
	}
	return p.host
}

// Warmup establishes the ControlMaster connection in the background.
func (p *Pool) Warmup() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.warmedUp {
		return nil
	}

	args := []string{
		"-fN", // Background, no command
		"-o", "ControlMaster=auto",
		"-o", fmt.Sprintf("ControlPath=%s", p.controlPath),
		"-o", "ControlPersist=60",
		"-p", fmt.Sprintf("%d", p.port),
		p.sshTarget(),
	}

	cmd := exec.Command("ssh", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh warmup failed: %w", err)
	}

	p.warmedUp = true
	return nil
}

// CloseAll tears down the ControlMaster connection.
func (p *Pool) CloseAll() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.warmedUp {
		return nil
	}

	args := []string{
		"-O", "exit",
		"-o", fmt.Sprintf("ControlPath=%s", p.controlPath),
		p.sshTarget(),
	}

	cmd := exec.Command("ssh", args...)
	err := cmd.Run()
	p.warmedUp = false
	return err
}
