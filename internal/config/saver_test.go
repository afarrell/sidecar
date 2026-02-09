package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSave_PreservesUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	// Write a config file that includes a "prompts" key (not managed by Save)
	initial := []byte(`{
  "prompts": [
    {"name": "My Prompt", "ticketMode": "required", "body": "do the thing {{ticket}}"}
  ],
  "customKey": "should survive"
}`)
	if err := os.WriteFile(path, initial, 0644); err != nil {
		t.Fatal(err)
	}

	// Point Save() at our temp file
	SetTestConfigPath(path)
	defer ResetTestConfigPath()

	// Save a default config
	cfg := Default()
	if err := Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Read back and verify prompts and customKey still exist
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal saved config: %v", err)
	}

	if _, ok := raw["prompts"]; !ok {
		t.Error("Save() deleted 'prompts' key from config.json")
	}
	if _, ok := raw["customKey"]; !ok {
		t.Error("Save() deleted 'customKey' from config.json")
	}

	// Verify prompts content is intact
	var prompts []map[string]interface{}
	if err := json.Unmarshal(raw["prompts"], &prompts); err != nil {
		t.Fatalf("unmarshal prompts: %v", err)
	}
	if len(prompts) != 1 {
		t.Errorf("got %d prompts, want 1", len(prompts))
	}
	if prompts[0]["name"] != "My Prompt" {
		t.Errorf("got prompt name %q, want 'My Prompt'", prompts[0]["name"])
	}

	// Verify managed keys are also present
	if _, ok := raw["projects"]; !ok {
		t.Error("Save() did not write 'projects' key")
	}
	if _, ok := raw["plugins"]; !ok {
		t.Error("Save() did not write 'plugins' key")
	}
}

func TestSave_RemoteConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	SetTestConfigPath(path)
	defer ResetTestConfigPath()

	cfg := Default()
	cfg.Projects.List = []ProjectConfig{
		{
			Name: "Remote Project",
			Path: "/home/user/project",
			Remote: &RemoteConfig{
				Host:    "dev.example.com",
				User:    "deploy",
				Port:    2222,
				UseMosh: true,
			},
		},
	}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if len(loaded.Projects.List) != 1 {
		t.Fatalf("got %d projects, want 1", len(loaded.Projects.List))
	}

	r := loaded.Projects.List[0].Remote
	if r == nil {
		t.Fatal("Remote should not be nil after round-trip")
	}
	if r.Host != "dev.example.com" {
		t.Errorf("Host = %q, want 'dev.example.com'", r.Host)
	}
	if r.User != "deploy" {
		t.Errorf("User = %q, want 'deploy'", r.User)
	}
	if r.Port != 2222 {
		t.Errorf("Port = %d, want 2222", r.Port)
	}
	if !r.UseMosh {
		t.Error("UseMosh should be true")
	}
}

func TestSave_WorksWithNoExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	SetTestConfigPath(path)
	defer ResetTestConfigPath()

	cfg := Default()
	if err := Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file was created and is valid JSON
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if _, ok := raw["projects"]; !ok {
		t.Error("missing 'projects' key")
	}
}
