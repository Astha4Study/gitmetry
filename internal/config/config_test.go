package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "GITHUB_TOKEN=abc123\nGITMETRY_OUTPUT_DIR=custom_out\n# comment\n\nGITHUB_TOKEN=ignored"
	if err := os.WriteFile(envPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// Save and restore environment.
	oldToken, hadToken := os.LookupEnv("GITHUB_TOKEN")
	oldOut, hadOut := os.LookupEnv("GITMETRY_OUTPUT_DIR")
	os.Unsetenv("GITHUB_TOKEN")
	os.Unsetenv("GITMETRY_OUTPUT_DIR")
	defer func() {
		os.Unsetenv("GITHUB_TOKEN")
		os.Unsetenv("GITMETRY_OUTPUT_DIR")
		if hadToken {
			os.Setenv("GITHUB_TOKEN", oldToken)
		}
		if hadOut {
			os.Setenv("GITMETRY_OUTPUT_DIR", oldOut)
		}
	}()

	// Point the loader at our temp dir.
	oldWD, _ := os.Getwd()
	defer os.Chdir(oldWD)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	cfg := FromEnv()
	if cfg.GitHubToken != "abc123" {
		t.Errorf("expected token abc123, got %q", cfg.GitHubToken)
	}
	if cfg.OutputDir != "custom_out" {
		t.Errorf("expected output dir custom_out, got %q", cfg.OutputDir)
	}
}

func TestLoadConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gitmetry.json")
	content := `{
  "extensions": [".go", ".html", ".ino"],
  "excluded_dirs": ["vendor", "tmp"],
  "output_dir": "reports",
  "workers": 3
}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// Environment variables intentionally take precedence over the config
	// file, so clear them to assert the file values.
	oldOut, hadOut := os.LookupEnv("GITMETRY_OUTPUT_DIR")
	os.Unsetenv("GITMETRY_OUTPUT_DIR")
	defer func() {
		if hadOut {
			os.Setenv("GITMETRY_OUTPUT_DIR", oldOut)
		}
	}()

	cfg := Load(path)
	if cfg.ConfigPath != path {
		t.Errorf("expected config path %q, got %q", path, cfg.ConfigPath)
	}
	if len(cfg.Extensions) != 3 {
		t.Errorf("expected 3 extensions, got %v", cfg.Extensions)
	}
	if cfg.OutputDir != "reports" {
		t.Errorf("expected output dir reports, got %q", cfg.OutputDir)
	}
	if cfg.Workers != 3 {
		t.Errorf("expected 3 workers, got %d", cfg.Workers)
	}
	if len(cfg.ExcludedDirs) != 2 {
		t.Errorf("expected 2 excluded dirs, got %v", cfg.ExcludedDirs)
	}
}

func TestLoadConfigFileInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gitmetry.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := Load(path)
	if cfg.ConfigPath != "" {
		t.Errorf("invalid config should not be marked loaded, got %q", cfg.ConfigPath)
	}
}

func TestRequireToken(t *testing.T) {
	cfg := Default()
	if err := RequireToken(cfg); err == nil {
		t.Error("expected error when token missing")
	}
	cfg.GitHubToken = "token"
	if err := RequireToken(cfg); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
