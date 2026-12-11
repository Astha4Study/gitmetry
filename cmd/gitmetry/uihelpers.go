package main

import (
	"fmt"
	"os"

	"gitmetry/internal/ui"
)

// uiInfo prints an info line to stderr (keeps stdout clean for piped data).
func uiInfo(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}

// uiSuccess prints a success line.
func uiSuccess(msg string) {
	fmt.Fprintln(os.Stderr, "  ✔ "+msg)
}

// uiWarn prints a warning line.
func uiWarn(msg string) {
	fmt.Fprintln(os.Stderr, "  ⚠ "+msg)
}

// uiError prints an error line.
func uiError(err error) {
	fmt.Fprintln(os.Stderr, "  ✖ "+err.Error())
}

// banner renders the Gitmetry banner plus tagline.
func banner() string {
	return ui.Banner() + "\n" + ui.Tagline
}
