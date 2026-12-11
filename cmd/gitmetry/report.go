package main

import (
	"fmt"
)

// uiReport shows a summary of the last analysis run.
func (a *App) uiReport() error {
	if len(a.lastReports) == 0 {
		uiWarn("No analysis results yet. Run a scan first.")
		return nil
	}
	printSummary(a.lastReports)
	fmt.Println()
	uiInfo(fmt.Sprintf("  %d repositories analyzed.", len(a.lastReports)))
	return nil
}

// cmdReport implements `gitmetry report` on the CLI.
func (a *App) cmdReport(args []string) error {
	if len(a.lastReports) == 0 {
		uiWarn("No analysis results yet.")
		return nil
	}
	printSummary(a.lastReports)
	return nil
}
