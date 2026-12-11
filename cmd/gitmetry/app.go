package main

import (
	"context"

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
