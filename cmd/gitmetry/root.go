package main

import (
	"fmt"
	"os"
	"strings"

	"gitmetry/internal/config"
	"gitmetry/internal/ui"
	"golang.org/x/term"
)

// Run is the top-level command dispatcher. With no arguments it launches
// the interactive menu; otherwise it dispatches to subcommands.
func (a *App) Run(args []string) error {
	if a.cfg == nil {
		a.cfg = config.FromEnv()
	}

	if len(args) == 0 {
		return a.interactive()
	}

	switch args[0] {
	case "scan":
		return a.cmdScan(args[1:])
	case "profile", "profile-scan":
		return a.cmdProfile(args[1:])
	case "export":
		return a.cmdExport(args[1:])
	case "report":
		return a.cmdReport(args[1:])
	case "version", "-v", "--version":
		return a.cmdVersion()
	case "help", "-h", "--help":
		a.cmdHelp()
		return nil
	default:
		return fmt.Errorf("unknown command: %q — run 'gitmetry help' for usage", args[0])
	}
}

// interactive presents the ASCII menu when no subcommand is given.
func (a *App) interactive() error {
	printHeader()

	firstRun := true
	for {
		if a.cfg.GitHubToken == "" {
			fmt.Println()
			fmt.Println("  Enter your GitHub Personal Access Token (required for API access).")
			fmt.Println("  The token is kept in memory only and is never written to reports.")
			fmt.Println()
			tok, err := ui.RequireTokenUI()
			if err != nil {
				return err
			}
			a.cfg.GitHubToken = strings.TrimSpace(tok)
			if a.cfg.GitHubToken == "" {
				uiWarn("Empty token; GitHub API features will not work. Set GITHUB_TOKEN.")
			}
		}

		if !firstRun {
			fmt.Println()
		}
		firstRun = false

		menu := []ui.Option{
			{Label: "🔍  Scan a Single Repository", Action: func() { _ = a.uiScanSingle() }},
			{Label: "📦  Scan Multiple Repositories (from a list)", Action: func() { _ = a.uiScanList() }},
			{Label: "👤  Scan a GitHub Profile (your account / another)", Action: func() { _ = a.uiScanProfile() }},
			{Label: "🔒  Scan My Private Repositories", Action: func() { _ = a.uiScanPrivate() }},
			{Label: "📤  Export Results (CSV / JSON)", Action: func() { _ = a.uiExport() }},
			{Label: "📊  Last Analysis Summary", Action: func() { _ = a.uiReport() }},
			{Label: "🔑  Change GitHub Token", Action: func() { _ = a.uiChangeToken() }},
			{Label: "ℹ️  Information & Help", Action: func() { a.cmdHelp() }},
			{Label: "🚪  Exit", Action: func() { ui.ExitMessage(); os.Exit(0) }},
		}

		if _, ok := ui.Select("Select Gitmetry Menu", menu); !ok {
			ui.ExitMessage()
			return nil
		}
	}
}

// printHeader clears the screen (when attached to a terminal) and prints the
// banner and hints once.
func printHeader() {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		ui.ClearScreen()
	}
	fmt.Println(banner())
	fmt.Println(strings.Repeat("─", 64))
	uiInfo("")
	uiInfo("  🕹️  Use the arrow keys ▲▼ to navigate and Enter to select.")
}

// uiChangeToken lets the user replace the current GitHub token.
func (a *App) uiChangeToken() error {
	tok, err := ui.RequireTokenUI()
	if err != nil {
		return err
	}
	a.cfg.GitHubToken = strings.TrimSpace(tok)
	if a.cfg.GitHubToken != "" {
		uiSuccess("Token updated.")
	} else {
		uiWarn("Token cleared.")
	}
	return nil
}
