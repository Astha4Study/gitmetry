// Package config handles loading Gitmetry configuration, including the
// GitHub token, output directory, and source-analysis settings.
package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config holds the runtime configuration for Gitmetry.
type Config struct {
	// GitHubToken is the Personal Access Token used for GitHub API calls.
	GitHubToken string
	// OutputDir is the directory where exported reports are written.
	OutputDir string
	// Extensions overrides the analyzer's default source extensions when set.
	Extensions []string
	// ExcludedDirs overrides the analyzer's default excluded directories.
	ExcludedDirs []string
	// Workers is the number of concurrent workers (0 means use CPU count).
	Workers int
	// ConfigPath is the config file that was loaded, if any.
	ConfigPath string
}

// FileConfig is the JSON schema accepted by the gitmetry.json config file.
type FileConfig struct {
	Extensions   []string `json:"extensions"`
	ExcludedDirs []string `json:"excluded_dirs"`
	OutputDir    string   `json:"output_dir"`
	Workers      int      `json:"workers"`
}

// Default returns a Config populated with default values.
func Default() *Config {
	return &Config{
		GitHubToken: "",
		OutputDir:   "out",
	}
}

// Load builds configuration from an optional config file, a .env file, and
// environment variables. Environment variables take precedence.
//
// If configPath is empty, Gitmetry looks for gitmetry.json in the working
// directory, the configs directory, and the executable directory.
func Load(configPath string) *Config {
	cfg := Default()

	if configPath == "" {
		configPath = findConfigFile()
	}
	if configPath != "" {
		if err := applyConfigFile(cfg, configPath); err == nil {
			cfg.ConfigPath = configPath
		}
	}

	// Load .env file if present.
	loadDotEnv(cfg)

	// Environment variables take precedence over files.
	if v := os.Getenv("GITHUB_TOKEN"); v != "" {
		cfg.GitHubToken = strings.TrimSpace(v)
	}
	if v := os.Getenv("GITMETRY_OUTPUT_DIR"); v != "" {
		cfg.OutputDir = v
	}

	return cfg
}

// FromEnv is a convenience wrapper around Load with automatic config lookup.
func FromEnv() *Config {
	return Load("")
}

// findConfigFile returns the first existing config file path, or "".
func findConfigFile() string {
	candidates := []string{
		"gitmetry.json",
		filepath.Join("configs", "gitmetry.json"),
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "gitmetry.json"))
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// applyConfigFile reads a JSON config file into cfg.
func applyConfigFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var fc FileConfig
	if err := json.Unmarshal(data, &fc); err != nil {
		return fmt.Errorf("parse config %s: %w", path, err)
	}
	if len(fc.Extensions) > 0 {
		cfg.Extensions = fc.Extensions
	}
	if len(fc.ExcludedDirs) > 0 {
		cfg.ExcludedDirs = fc.ExcludedDirs
	}
	if fc.OutputDir != "" {
		cfg.OutputDir = fc.OutputDir
	}
	if fc.Workers > 0 {
		cfg.Workers = fc.Workers
	}
	return nil
}

// loadDotEnv reads a .env file, if it exists, into the environment.
func loadDotEnv(cfg *Config) {
	candidates := []string{
		".env",
		filepath.Join("configs", ".env"),
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), ".env"))
	}

	for _, path := range candidates {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		parseDotEnv(bufio.NewReader(f))
		f.Close()
		return
	}
}

// parseDotEnv reads KEY=VALUE lines from r and sets them as environment
// variables. Lines starting with '#' are ignored, as are blank lines.
func parseDotEnv(r *bufio.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.IndexByte(line, '='); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

// RequireToken ensures a GitHub token is configured. It returns an error
// with a helpful message when it is missing.
func RequireToken(cfg *Config) error {
	if cfg.GitHubToken == "" {
		return fmt.Errorf("GITHUB_TOKEN is not set. Set it via an environment variable, a .env file, " +
			"or run interactively and paste it (see .env.example). A token is required for GitHub API access.")
	}
	return nil
}
