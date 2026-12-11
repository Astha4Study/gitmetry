package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"gitmetry/internal/config"
	"gitmetry/internal/exporter"
	"gitmetry/internal/github"
	"gitmetry/internal/metrics"
)

// cmdProfile implements `gitmetry profile <username>` — it lists all public
// repositories of a GitHub user and analyzes each of them.
func (a *App) cmdProfile(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: gitmetry profile <username>")
	}
	username := strings.TrimSpace(args[0])
	if username == "" {
		return fmt.Errorf("username must not be empty")
	}
	if err := config.RequireToken(a.cfg); err != nil {
		return err
	}

	gh := github.NewClient(a.cfg.GitHubToken)
	fmt.Printf("  Extracting repositories for %q...\n", username)
	repos, err := gh.ListUserRepos(a.ctx, username)
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}
	if len(repos) == 0 {
		return fmt.Errorf("no public repositories found for %q", username)
	}
	fmt.Printf("  Found %d repositories.\n", len(repos))

	specs := make([]metrics.RepoSpec, 0, len(repos))
	for _, name := range repos {
		if spec, err := metrics.NewRepoSpec(name); err == nil {
			specs = append(specs, spec)
		}
	}

	dir := a.cfg.OutputDir
	if dir == "" {
		dir = config.Default().OutputDir
	}

	collector := &metrics.Collector{
		GitHub:     gh,
		WorkDir:    filepath.Join(dir, ".work"),
		LOCOptions: a.locOptions("", ""),
	}
	reports, err := runWorkers(a.ctx, collector, specs, a.effectiveWorkers())
	if err != nil {
		return err
	}

	pathOut, err := exporter.WriteCSV(dir, reports)
	if err != nil {
		return err
	}

	a.lastReports = reports
	printSummary(reports)
	fmt.Printf("  ✔ Report exported to: %s\n", pathOut)
	return nil
}
