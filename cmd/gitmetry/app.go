package main

import (
	"context"
	"os"
	"path/filepath"

	"gitmetry/internal/config"
	"gitmetry/internal/metrics"
)

// App holds shared dependencies for all commands.
type App struct {
	ctx context.Context
	cfg *config.Config
	// scanRepos accumulates repository identifiers passed as positional
	// arguments. It is set by the UI before calling cmdScan.
	scanRepos []string
	// lastReports caches the most recent scan results so that the report
	// and export commands can reuse them within a single session.
	lastReports []metrics.Report
}

// newApp builds an App with loaded configuration. It performs no I/O so it
// can be used across all commands.
func newApp(ctx context.Context) *App {
	return &App{ctx: ctx, cfg: config.FromEnv()}
}

// outputDir returns the effective output directory. A relative path is
// anchored to the directory containing the executable, so reports always
// land next to gitmetry.exe regardless of the current working directory.
func (a *App) outputDir() string {
	dir := a.cfg.OutputDir
	if dir == "" {
		dir = config.Default().OutputDir
	}
	if exe, err := os.Executable(); err == nil {
		dir = resolveOutputDir(exe, dir)
	}
	return dir
}

// resolveOutputDir anchors a relative output directory to the directory that
// contains the given executable path. Absolute directories are returned
// unchanged.
func resolveOutputDir(exePath, dir string) string {
	if dir == "" || filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(filepath.Dir(exePath), dir)
}
