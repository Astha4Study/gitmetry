package main

import "fmt"

// cmdHelp prints usage information.
func (a *App) cmdHelp() {
	fmt.Println("GITMETRY — Repository Intelligence CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gitmetry                          Launch the interactive menu (arrow keys)")
	fmt.Println("  gitmetry scan [URL|owner/repo]    Analyze a single repository")
	fmt.Println("  gitmetry scan --input list.txt    Analyze many repositories from a list")
	fmt.Println("  gitmetry profile <username>       Analyze all public repositories of a user")
	fmt.Println("  gitmetry export --format csv      Export results to CSV")
	fmt.Println("  gitmetry export --format json     Export results to JSON")
	fmt.Println("  gitmetry report                   Show the last analysis summary")
	fmt.Println("  gitmetry version                  Print the version")
	fmt.Println("  gitmetry help                     Show this help")
	fmt.Println()
	fmt.Println("Interactive menu:")
	fmt.Println("  Use the arrow keys ▲▼ to move, Enter to select, and Ctrl+C to quit.")
	fmt.Println("  The 'Scan a GitHub Profile' option auto-detects the token owner and")
	fmt.Println("  can analyze all public repositories of any account.")
	fmt.Println()
	fmt.Println("Scan flags:")
	fmt.Println("  --input <file>         File listing repositories (one per line)")
	fmt.Println("  --output <dir>         Output directory (default: ./out)")
	fmt.Println("  --format <csv|json>    Output format (default: csv)")
	fmt.Println("  --workers <n>          Number of concurrent workers (default: CPU count)")
	fmt.Println("  --ext <list>           Comma-separated source extensions to count")
	fmt.Println("  --exclude-dir <list>   Comma-separated directory names to skip")
	fmt.Println("  --config <file>        Path to a gitmetry.json config file")
	fmt.Println("  --verbose              Enable verbose logging")
	fmt.Println()
	fmt.Println("Configuration:")
	fmt.Println("  Set GITHUB_TOKEN via an environment variable or a .env file.")
	fmt.Println("  Optional settings can live in gitmetry.json (extensions, excluded_dirs,")
	fmt.Println("  output_dir, workers). See .env.example and README.md for details.")
}
