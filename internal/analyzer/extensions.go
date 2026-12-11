// Package analyzer implements source-code analysis for Gitmetry: source
// file detection, exclusion handling, and eligible line-of-code (LOC)
// counting.
package analyzer

import (
	"path/filepath"
	"strings"
)

// DefaultExtensions lists the source file extensions counted by default.
// It covers common general-purpose, web, scripting, query, functional,
// systems, mobile, and hardware languages. Users can override this list via
// the --ext flag or a config file.
var DefaultExtensions = []string{
	// General-purpose / backend
	".go", ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs",
	".py", ".java", ".php", ".rs", ".cpp", ".cc", ".c", ".h", ".hpp",
	".cs", ".rb", ".swift", ".kt", ".kts", ".scala", ".dart", ".lua", ".r",
	// Web / frontend
	".vue", ".svelte", ".html", ".htm", ".css", ".scss", ".sass", ".less",
	// Shell / scripting
	".sh", ".bash", ".zsh", ".fish", ".ps1", ".bat", ".cmd", ".pl",
	// Data / query / schema
	".sql", ".graphql", ".gql", ".proto",
	// Functional
	".ex", ".exs", ".erl", ".hs", ".clj", ".cljs",
	// Systems / mobile / hardware
	".m", ".mm", ".asm", ".s", ".sol", ".ino", ".v", ".sv",
}

// DefaultExcludedDirs lists directories that are never scanned for source
// code.
var DefaultExcludedDirs = []string{
	"node_modules", "vendor", "dist", "build", ".git", "coverage",
	".next", ".nuxt", "target", "bin", "obj", ".venv", "venv",
	"__pycache__", ".gradle", ".idea", ".vscode", "Pods", ".cache",
}

// Extensions is a set of accepted source file extensions (with leading dot).
type Extensions map[string]bool

// NewExtensions builds an Extensions set from a list of extension strings,
// normalizing them to lowercase with a leading dot.
func NewExtensions(list []string) Extensions {
	set := Extensions{}
	for _, e := range list {
		e = strings.TrimSpace(strings.ToLower(e))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		set[e] = true
	}
	return set
}

// Has reports whether the given extension is accepted.
func (s Extensions) Has(ext string) bool {
	return s[strings.ToLower(ext)]
}

// Exclusions is a set of directory names excluded from scanning.
type Exclusions map[string]bool

// NewExclusions builds an Exclusions set from a list of directory names.
func NewExclusions(list []string) Exclusions {
	set := Exclusions{}
	for _, d := range list {
		d = strings.TrimSpace(d)
		if d != "" {
			set[d] = true
		}
	}
	return set
}

// Excluded reports whether the directory name is excluded.
func (s Exclusions) Excluded(name string) bool {
	return s[name]
}

// IsSourceFile reports whether the path ends with an accepted extension and
// is not itself a hidden or excluded file.
func IsSourceFile(path string, exts Extensions) bool {
	base := filepath.Base(path)
	if strings.HasPrefix(base, ".") {
		return false
	}
	return exts.Has(filepath.Ext(path))
}
