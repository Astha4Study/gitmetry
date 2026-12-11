package main

import (
	"runtime"
	"strings"

	"gitmetry/internal/analyzer"
)

// locOptions builds analyzer options from config values, then applies any
// command-line overrides (comma-separated extension or directory lists).
func (a *App) locOptions(extOverride, excludeOverride string) analyzer.LOCOptions {
	opts := analyzer.DefaultLOCOptions()

	if a.cfg != nil && len(a.cfg.Extensions) > 0 {
		opts.Extensions = analyzer.NewExtensions(a.cfg.Extensions)
	}
	if a.cfg != nil && len(a.cfg.ExcludedDirs) > 0 {
		opts.ExcludedDirs = analyzer.NewExclusions(a.cfg.ExcludedDirs)
	}

	if strings.TrimSpace(extOverride) != "" {
		opts.Extensions = analyzer.NewExtensions(splitCSV(extOverride))
	}
	if strings.TrimSpace(excludeOverride) != "" {
		opts.ExcludedDirs = analyzer.NewExclusions(splitCSV(excludeOverride))
	}

	return opts
}

// splitCSV splits a comma-separated list, trimming spaces and dropping
// empty entries.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// effectiveWorkers returns the worker count from config, or the CPU count.
func (a *App) effectiveWorkers() int {
	if a.cfg != nil && a.cfg.Workers > 0 {
		return a.cfg.Workers
	}
	return runtime.NumCPU()
}
