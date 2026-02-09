package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Projects.Mode != "single" {
		t.Errorf("got mode %q, want 'single'", cfg.Projects.Mode)
	}
	if !cfg.Plugins.GitStatus.Enabled {
		t.Error("git-status should be enabled by default")
	}
	if cfg.Plugins.GitStatus.RefreshInterval != time.Second {
		t.Errorf("got refresh %v, want 1s", cfg.Plugins.GitStatus.RefreshInterval)
	}
}

func TestLoadFrom_NonExistent(t *testing.T) {
	cfg, err := LoadFrom("/nonexistent/path/config.json")
	if err != nil {
		t.Errorf("should not error on missing file: %v", err)
	}
	if cfg == nil {
		t.Error("should return default config")
	}
}

func TestLoadFrom_ValidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	content := []byte(`{
		"plugins": {
			"git-status": {
				"enabled": false,
				"refreshInterval": "5s"
			}
		}
	}`)

	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if cfg.Plugins.GitStatus.Enabled {
		t.Error("git-status should be disabled")
	}
	if cfg.Plugins.GitStatus.RefreshInterval != 5*time.Second {
		t.Errorf("got refresh %v, want 5s", cfg.Plugins.GitStatus.RefreshInterval)
	}
	// Default values should still be present
	if !cfg.Plugins.TDMonitor.Enabled {
		t.Error("td-monitor should still be enabled (default)")
	}
}

func TestLoadFrom_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	if err := os.WriteFile(path, []byte(`{invalid`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadFrom(path)
	if err == nil {
		t.Error("should error on invalid JSON")
	}
}

func TestExpandPath(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		input  string
		expect string
	}{
		{"~/.claude", filepath.Join(home, ".claude")},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
	}

	for _, tc := range tests {
		got := ExpandPath(tc.input)
		if got != tc.expect {
			t.Errorf("ExpandPath(%q) = %q, want %q", tc.input, got, tc.expect)
		}
	}
}

func TestValidate(t *testing.T) {
	cfg := Default()
	cfg.Plugins.GitStatus.RefreshInterval = -1

	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate failed: %v", err)
	}

	// Negative values should be corrected
	if cfg.Plugins.GitStatus.RefreshInterval != time.Second {
		t.Errorf("got %v, want 1s after validation", cfg.Plugins.GitStatus.RefreshInterval)
	}
}

func TestLoadFrom_ProjectsList(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")

	// Create a test project directory
	testProjectDir := filepath.Join(dir, "myproject")
	if err := os.MkdirAll(testProjectDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := []byte(`{
		"projects": {
			"list": [
				{"name": "My Project", "path": "` + testProjectDir + `"},
				{"name": "Tilde Project", "path": "~/code/test"}
			]
		}
	}`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if len(cfg.Projects.List) != 2 {
		t.Errorf("got %d projects, want 2", len(cfg.Projects.List))
	}

	// Check first project
	if cfg.Projects.List[0].Name != "My Project" {
		t.Errorf("got name %q, want 'My Project'", cfg.Projects.List[0].Name)
	}
	if cfg.Projects.List[0].Path != testProjectDir {
		t.Errorf("got path %q, want %q", cfg.Projects.List[0].Path, testProjectDir)
	}

	// Check tilde expansion
	home, _ := os.UserHomeDir()
	expectedPath := filepath.Join(home, "code/test")
	if cfg.Projects.List[1].Path != expectedPath {
		t.Errorf("got path %q, want %q (tilde expanded)", cfg.Projects.List[1].Path, expectedPath)
	}
}

func TestLoadFrom_ProjectsWithRemote(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")

	content := []byte(`{
		"projects": {
			"list": [
				{
					"name": "Remote Server",
					"path": "/home/user/project",
					"remote": {
						"host": "dev.example.com",
						"user": "deploy",
						"port": 2222,
						"useMosh": true
					}
				}
			]
		}
	}`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if len(cfg.Projects.List) != 1 {
		t.Fatalf("got %d projects, want 1", len(cfg.Projects.List))
	}

	p := cfg.Projects.List[0]
	if p.Remote == nil {
		t.Fatal("Remote should not be nil")
	}
	if p.Remote.Host != "dev.example.com" {
		t.Errorf("got host %q, want 'dev.example.com'", p.Remote.Host)
	}
	if p.Remote.User != "deploy" {
		t.Errorf("got user %q, want 'deploy'", p.Remote.User)
	}
	if p.Remote.Port != 2222 {
		t.Errorf("got port %d, want 2222", p.Remote.Port)
	}
	if !p.Remote.UseMosh {
		t.Error("useMosh should be true")
	}
}

func TestLoadFrom_ProjectsWithoutRemote(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")

	projDir := filepath.Join(dir, "local")
	if err := os.MkdirAll(projDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := []byte(`{
		"projects": {
			"list": [
				{"name": "Local", "path": "` + projDir + `"}
			]
		}
	}`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if cfg.Projects.List[0].Remote != nil {
		t.Error("Remote should be nil when not present in config")
	}
}

func TestLoadFrom_ProjectsPartialRemote(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")

	content := []byte(`{
		"projects": {
			"list": [
				{
					"name": "Minimal Remote",
					"path": "/srv/app",
					"remote": {"host": "prod.example.com"}
				}
			]
		}
	}`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	r := cfg.Projects.List[0].Remote
	if r == nil {
		t.Fatal("Remote should not be nil")
	}
	if r.Host != "prod.example.com" {
		t.Errorf("got host %q, want 'prod.example.com'", r.Host)
	}
	if r.EffectivePort() != 22 {
		t.Errorf("EffectivePort() = %d, want 22", r.EffectivePort())
	}
}

func TestFindProject(t *testing.T) {
	cfg := Default()
	cfg.Projects.List = []ProjectConfig{
		{Name: "Alpha", Path: "/path/alpha"},
		{Name: "Beta", Path: "/path/beta"},
	}

	found := cfg.Projects.FindProject("/path/beta")
	if found == nil {
		t.Fatal("FindProject should find /path/beta")
	}
	if found.Name != "Beta" {
		t.Errorf("got name %q, want 'Beta'", found.Name)
	}

	notFound := cfg.Projects.FindProject("/path/gamma")
	if notFound != nil {
		t.Error("FindProject should return nil for unknown path")
	}
}

func TestRemoteConfig_SSHTarget(t *testing.T) {
	tests := []struct {
		name   string
		remote RemoteConfig
		want   string
	}{
		{"with user", RemoteConfig{Host: "example.com", User: "admin"}, "admin@example.com"},
		{"without user", RemoteConfig{Host: "example.com"}, "example.com"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.remote.SSHTarget()
			if got != tc.want {
				t.Errorf("SSHTarget() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRemoteConfig_EffectivePort(t *testing.T) {
	tests := []struct {
		name string
		port int
		want int
	}{
		{"default", 0, 22},
		{"custom", 2222, 2222},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := RemoteConfig{Host: "example.com", Port: tc.port}
			if got := r.EffectivePort(); got != tc.want {
				t.Errorf("EffectivePort() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestLoadFrom_EmptyProjectsList(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")

	content := []byte(`{
		"projects": {
			"mode": "single"
		}
	}`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if len(cfg.Projects.List) != 0 {
		t.Errorf("got %d projects, want 0", len(cfg.Projects.List))
	}
}
