package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"gitmetry/internal/config"
	"gitmetry/internal/github"
	"gitmetry/internal/metrics"
	"gitmetry/internal/ui"
)

// uiScanSingle prompts for a single repository and analyzes it.
func (a *App) uiScanSingle() error {
	fmt.Println()
	fmt.Println("  ── Scan a Single Repository ──")
	fmt.Println("  Enter a GitHub URL or an owner/repository name.")
	fmt.Println("  Example: https://github.com/facebook/react  or  facebook/react")
	fmt.Println()
	repo, err := ui.PromptString("Repository", "")
	if err != nil {
		return err
	}
	repo = strings.TrimSpace(repo)
	if repo == "" {
		uiWarn("Empty input. Cancelled.")
		return nil
	}

	a.scanRepos = []string{repo}
	return a.cmdScan(nil)
}

// uiScanList prompts for a path to a list file and analyzes all repos in it.
func (a *App) uiScanList() error {
	fmt.Println()
	fmt.Println("  ── Scan Many Repositories ──")
	fmt.Println("  The file must contain one repository per line (URL or owner/repo).")
	fmt.Println("  Blank lines and lines starting with '#' are ignored.")
	fmt.Println()
	path, err := ui.PromptString("Path to repository list", "")
	if err != nil {
		return err
	}
	path = strings.TrimSpace(path)
	if path == "" {
		uiWarn("Empty input. Cancelled.")
		return nil
	}

	a.scanRepos = nil
	return a.cmdScan([]string{"--input", path})
}

// scanPrivateRepos scans only the private repositories owned by the
// authenticated account. It is reachable from the profile submenu so
// private repositories never mix with public scans.
func (a *App) scanPrivateRepos() error {
	fmt.Println()
	fmt.Println("  ── Scan My Private Repositories ──")
	fmt.Println("  Only private repositories owned by your account will be extracted")
	fmt.Println("  and analyzed automatically.")
	fmt.Println()

	gh := github.NewClient(a.cfg.GitHubToken)

	uiInfo("  Extracting private repositories...")
	repos, err := gh.ListMyPrivateRepos(a.ctx)
	if err != nil {
		return fmt.Errorf("failed to list private repositories: %w", err)
	}
	if len(repos) == 0 {
		uiWarn("No private repositories found for your account. If you expected some, your GitHub token likely lacks permission to access them — generate a token with the appropriate scopes (or repository read permissions).")
		return nil
	}

	uiInfo(fmt.Sprintf("  Found %d private repositories. Starting analysis...", len(repos)))

	specs := make([]metrics.RepoSpec, 0, len(repos))
	for _, name := range repos {
		if spec, err := metrics.NewRepoSpec(name); err == nil {
			specs = append(specs, spec)
		}
	}

	dir := a.outputDir()

	collector := &metrics.Collector{
		GitHub:     gh,
		WorkDir:    filepath.Join(dir, ".work"),
		LOCOptions: a.locOptions("", ""),
	}

	reports, err := runWorkers(a.ctx, collector, specs, a.effectiveWorkers())
	if err != nil {
		return err
	}

	pathOut, err := exportReports(dir, "csv", reports)
	if err != nil {
		return err
	}
	a.lastReports = reports
	printSummary(reports)
	uiInfo(fmt.Sprintf("  ✔ Report exported to: %s", pathOut))
	return nil
}

// uiScanProfile scans the authenticated account's repositories by default,
// or lets the user choose another username. It auto-detects the account
// owner from the token so the user does not have to type their own name.
func (a *App) uiScanProfile() error {
	fmt.Println()
	fmt.Println("  ── Scan a GitHub Profile ──")
	fmt.Println("  All public repositories of the selected account will be extracted")
	fmt.Println("  and analyzed automatically.")
	fmt.Println()

	if err := config.RequireToken(a.cfg); err != nil {
		return err
	}

	gh := github.NewClient(a.cfg.GitHubToken)

	var username string
	currentUser, userErr := gh.GetCurrentUser(a.ctx)
	if userErr == nil && currentUser != nil && currentUser.Login != "" {
		login := currentUser.Login
		uiSuccess(fmt.Sprintf("Detected account: %s", login))

		choices := []ui.Option{
			{Label: fmt.Sprintf("👤  Scan my account (%s)", login)},
			{Label: "🔒  Scan my private repositories"},
			{Label: "✍️  Scan another account (type a username)"},
		}
		sel, ok := ui.Select("Choose target", choices)
		if !ok {
			return nil
		}
		if sel.Label == choices[1].Label {
			return a.scanPrivateRepos()
		}
		if sel.Label == choices[0].Label {
			username = login
		} else {
			name, err := ui.PromptString("GitHub username", "")
			if err != nil {
				return err
			}
			username = strings.TrimSpace(name)
		}
	} else {
		name, err := ui.PromptString("GitHub username", "")
		if err != nil {
			return err
		}
		username = strings.TrimSpace(name)
	}

	if username == "" {
		uiWarn("Username is empty. Cancelled.")
		return nil
	}

	uiInfo(fmt.Sprintf("  Extracting repositories for %q...", username))
	repos, err := gh.ListUserRepos(a.ctx, username)
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}
	if len(repos) == 0 {
		uiWarn(fmt.Sprintf("No public repositories found for %q (or the username does not exist).", username))
		return nil
	}

	uiInfo(fmt.Sprintf("  Found %d repositories. Starting analysis...", len(repos)))

	specs := make([]metrics.RepoSpec, 0, len(repos))
	for _, name := range repos {
		if spec, err := metrics.NewRepoSpec(name); err == nil {
			specs = append(specs, spec)
		}
	}

	dir := a.outputDir()

	collector := &metrics.Collector{
		GitHub:     gh,
		WorkDir:    filepath.Join(dir, ".work"),
		LOCOptions: a.locOptions("", ""),
	}

	reports, err := runWorkers(a.ctx, collector, specs, a.effectiveWorkers())
	if err != nil {
		return err
	}

	pathOut, err := exportReports(dir, "csv", reports)
	if err != nil {
		return err
	}
	a.lastReports = reports
	printSummary(reports)
	uiInfo(fmt.Sprintf("  ✔ Report exported to: %s", pathOut))
	return nil
}
