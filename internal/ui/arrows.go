// Package ui provides the interactive terminal interface for Gitmetry: an
// ASCII banner, an arrow-navigable menu, prompts, and a progress spinner.
//
// The menu and prompts are powered by promptui (github.com/manifoldco/
// promptui), a mature open-source TUI library that handles terminal raw
// mode, arrow-key navigation, and rendering across platforms.
//
// When stdin is not a terminal (e.g. piped input or CI), the UI falls back
// to a simple text-based numbered menu so the CLI never blocks.
package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/manifoldco/promptui"
	"golang.org/x/term"
)

// Option is one selectable menu item for Select.
type Option struct {
	// Label is the text shown for the option.
	Label string
	// Action is invoked when the user selects this option. If nil, the
	// option is just returned.
	Action func()
	// Data carries arbitrary value associated with the option.
	Data any
}

// isTerminal reports whether stdin is an interactive terminal.
func isTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// sharedStdin is a single buffered reader for non-terminal (piped) input so
// that successive prompts do not lose buffered data.
var sharedStdin = bufio.NewReader(os.Stdin)

// readLine reads one line from the shared stdin reader.
func readLine() (string, error) {
	return sharedStdin.ReadString('\n')
}

// Select renders an arrow-navigable menu. On a terminal it uses promptui
// (arrow keys, reverse highlight, search). In non-terminal environments it
// falls back to a numbered text menu. It returns the selected option, or
// ok=false if the user aborts.
func Select(title string, options []Option) (Option, bool) {
	if isTerminal() {
		items := make([]string, len(options))
		for i, o := range options {
			items[i] = o.Label
		}

		prompt := promptui.Select{
			Label:             title,
			Items:             items,
			Size:              len(options),
			StartInSearchMode: false,
		}

		idx, _, err := prompt.Run()
		if err != nil {
			return Option{}, false
		}
		if idx < 0 || idx >= len(options) {
			return Option{}, false
		}
		opt := options[idx]
		if opt.Action != nil {
			opt.Action()
		}
		return opt, true
	}

	return fallbackSelect(sharedStdin, title, options)
}

// fallbackSelect is a simple numbered menu used when stdin is not a TTY.
func fallbackSelect(r io.Reader, title string, options []Option) (Option, bool) {
	br, ok := r.(*bufio.Reader)
	if !ok {
		br = bufio.NewReader(r)
	}
	if title != "" {
		fmt.Println("  " + title)
	}
	for i, o := range options {
		fmt.Printf("  %d) %s\n", i+1, o.Label)
	}
	fmt.Println()
	fmt.Printf("  Select a number [1-%d]: ", len(options))
	line, err := br.ReadString('\n')
	if err != nil {
		return Option{}, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 || n > len(options) {
		return Option{}, false
	}
	opt := options[n-1]
	if opt.Action != nil {
		opt.Action()
	}
	return opt, true
}

// PromptString asks the user for a free-form string. Defaults to def when
// the input is empty.
func PromptString(label, def string) (string, error) {
	if isTerminal() {
		prompt := promptui.Prompt{Label: label}
		if def != "" {
			prompt.Default = def
		}
		return prompt.Run()
	}

	r := seededReader()
	if def != "" {
		fmt.Printf("  %s [%s]: ", label, def)
	} else {
		fmt.Printf("  %s: ", label)
	}
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}

// seededReader returns the shared stdin reader (used by the fallback
// prompts). It exists so tests can reason about the single reader.
func seededReader() *bufio.Reader {
	return sharedStdin
}

// RequireTokenUI prompts for a GitHub token. The input is masked when
// attached to a terminal so the secret is not echoed.
func RequireTokenUI() (string, error) {
	if isTerminal() {
		prompt := promptui.Prompt{
			Label: "GitHub Personal Access Token",
			Mask:  '*',
		}
		tok, err := prompt.Run()
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(tok), nil
	}

	fmt.Print("  GitHub Personal Access Token: ")
	line, err := sharedStdin.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// Banner returns the ASCII art banner for Gitmetry.
func Banner() string {
	return `
  ██████╗ ██╗████████╗███╗   ███╗███████╗████████╗██████╗ ██╗   ██╗
 ██╔════╝ ██║╚══██╔══╝████╗ ████║██╔════╝╚══██╔══╝██╔══██╗╚██╗ ██╔╝
 ██║  ███╗██║   ██║   ██╔████╔██║█████╗     ██║   ██████╔╝ ╚████╔╝
 ██║   ██║██║   ██║   ██║╚██╔╝██║██╔══╝     ██║   ██╔══██╗  ╚██╔╝
 ╚██████╔╝██║   ██║   ██║ ╚═╝ ██║███████╗   ██║   ██║  ██║   ██║
  ╚═════╝ ╚═╝   ╚═╝   ╚═╝     ╚═╝╚══════╝   ╚═╝   ╚═╝  ╚═╝   ╚═╝
`
}

// Tagline is the subtitle printed under the banner.
const Tagline = "Repository Intelligence CLI — Measure repositories · Understand contributions · Generate insights"

// ClearScreen clears the terminal (best effort).
func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

// Divider prints a horizontal divider line.
func Divider() {
	fmt.Println("────────────────────────────────────────────────────────────────────────")
}

// ExitMessage prints a friendly exit message.
func ExitMessage() {
	fmt.Println()
	fmt.Println("  Thanks for using Gitmetry! 👋")
	fmt.Println()
}
