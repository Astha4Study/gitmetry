package main

import (
	"fmt"
	"strings"

	"gitmetry/internal/config"
	"gitmetry/internal/metrics"
	"gitmetry/internal/ui"
)

// cmdExport implements `gitmetry export --format csv|json`. It exports the
// most recently analyzed (cached) results.
func (a *App) cmdExport(args []string) error {
	format := "csv"
	outputDir := ""

	i := 0
	nextValue := func(flagName string) (string, error) {
		if i+1 >= len(args) {
			return "", fmt.Errorf("flag --%s requires a value", flagName)
		}
		i++
		return args[i], nil
	}
	for ; i < len(args); i++ {
		switch args[i] {
		case "--format", "-f":
			v, err := nextValue("format")
			if err != nil {
				return err
			}
			format = v
		case "--output", "-o":
			v, err := nextValue("output")
			if err != nil {
				return err
			}
			outputDir = v
		case "--help", "-h":
			fmt.Println("Usage: gitmetry export --format csv|json [--output dir]")
			return nil
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	dir := outputDir
	if dir == "" {
		dir = a.cfg.OutputDir
	}
	if dir == "" {
		dir = config.Default().OutputDir
	}

	if len(a.lastReports) > 0 {
		path, err := exportReports(dir, format, a.lastReports)
		if err != nil {
			return err
		}
		uiSuccess(fmt.Sprintf("Exported %d repositories to %s", len(a.lastReports), path))
		return nil
	}

	uiWarn("No cached results. Run a scan first.")
	return fmt.Errorf("nothing to export — run 'gitmetry scan' first")
}

// uiExport lets the user pick a format and exports cached results.
func (a *App) uiExport() error {
	fmt.Println()
	fmt.Println("  ── Export Results ──")
	if len(a.lastReports) == 0 {
		uiWarn("No cached results. Run a scan first.")
		return nil
	}

	formatOpts := []ui.Option{
		{Label: "📄  CSV (.csv)"},
		{Label: "🧾  JSON (.json)"},
	}
	sel, ok := ui.Select("Choose output format", formatOpts)
	if !ok {
		return nil
	}

	format := "csv"
	if strings.Contains(sel.Label, "JSON") {
		format = "json"
	}

	dir := a.cfg.OutputDir
	if dir == "" {
		dir = config.Default().OutputDir
	}

	path, err := exportReports(dir, format, a.lastReports)
	if err != nil {
		return err
	}
	uiSuccess(fmt.Sprintf("Exported %d repositories to %s", len(a.lastReports), path))
	return nil
}

// printSummary prints a compact table of analysis results.
func printSummary(reports []metrics.Report) {
	fmt.Println()
	fmt.Println("  ── Analysis Summary ──")
	for _, r := range reports {
		status := r.AnalysisStatus
		icon := "✔"
		if status == "partial" {
			icon = "⚠"
		} else if status == "failed" {
			icon = "✖"
		}
		fmt.Printf("  %s %s (%s)\n", icon, r.RepositoryName, status)
		fmt.Printf("     Commits: %7d | Contributors: %7d | LOC: %9d | Merged PRs: %7d\n",
			r.TotalCommits, r.NumberOfContributors, r.EligibleSourceLOC, r.TotalMergedPRs)
		fmt.Printf("     Activity: %s → %s (%d days)\n",
			emptyDate(r.FirstCommitDate), emptyDate(r.LastCommitDate), r.ActivitySpanDays)
		if r.AnalysisStatus == "partial" && r.AnalysisMessage != "" {
			fmt.Printf("     Note: %s\n", r.AnalysisMessage)
		}
	}
}

// emptyDate shows a placeholder for missing dates.
func emptyDate(d string) string {
	if d == "" {
		return "-"
	}
	return d
}
