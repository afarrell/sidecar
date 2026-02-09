package remote

import "testing"

func TestPool_New(t *testing.T) {
	p := NewPool("example.com", "deploy", 0)

	if p.host != "example.com" {
		t.Errorf("expected host 'example.com', got %q", p.host)
	}
	if p.user != "deploy" {
		t.Errorf("expected user 'deploy', got %q", p.user)
	}
	if p.port != 22 {
		t.Errorf("expected default port 22, got %d", p.port)
	}
	if p.warmedUp {
		t.Error("new pool should not be warmed up")
	}
}

func TestPool_NewCustomPort(t *testing.T) {
	p := NewPool("example.com", "", 2222)
	if p.port != 2222 {
		t.Errorf("expected port 2222, got %d", p.port)
	}
}

func TestPool_CloseAll_NotWarmedUp(t *testing.T) {
	p := NewPool("example.com", "deploy", 22)
	// CloseAll on a pool that was never warmed up should be a no-op.
	if err := p.CloseAll(); err != nil {
		t.Errorf("CloseAll on cold pool should not error, got: %v", err)
	}
}

func TestPool_SSHTarget(t *testing.T) {
	p := NewPool("example.com", "deploy", 22)
	if got := p.sshTarget(); got != "deploy@example.com" {
		t.Errorf("expected 'deploy@example.com', got %q", got)
	}

	p2 := NewPool("example.com", "", 22)
	if got := p2.sshTarget(); got != "example.com" {
		t.Errorf("expected 'example.com', got %q", got)
	}
}
