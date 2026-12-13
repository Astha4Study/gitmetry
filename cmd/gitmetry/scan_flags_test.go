package main

import (
	"path/filepath"
	"testing"
)

func TestResolveOutputDir(t *testing.T) {
	exeDir := filepath.Join("app", "bin")
	exe := filepath.Join(exeDir, "gitmetry.exe")
	absDir := t.TempDir() // guaranteed absolute on every OS

	cases := []struct {
		name, dir, want string
	}{
		{"relative anchored to exe dir", "out", filepath.Join(exeDir, "out")},
		{"empty stays empty", "", ""},
		{"absolute unchanged", absDir, absDir},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveOutputDir(exe, tc.dir); got != tc.want {
				t.Errorf("resolveOutputDir(%q, %q) = %q, want %q", exe, tc.dir, got, tc.want)
			}
		})
	}
}

func TestParseScanFlagsPositionalAndFlagsMix(t *testing.T) {
	opts, err := parseScanFlags([]string{
		"octocat/Hello-World",
		"--output", "out",
		"--workers", "4",
		"--verbose",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(opts.positional) != 1 {
		t.Errorf("expected 1 positional, got %v", opts.positional)
	}
	if opts.positional[0] != "octocat/Hello-World" {
		t.Errorf("unexpected positional: %q", opts.positional[0])
	}
	if opts.outputDir != "out" {
		t.Errorf("expected outputDir out, got %q", opts.outputDir)
	}
	if opts.concurrent != 4 {
		t.Errorf("expected workers 4, got %d", opts.concurrent)
	}
	if !opts.verbose {
		t.Error("expected verbose true")
	}
}

func TestParseScanFlagsDefaults(t *testing.T) {
	opts, err := parseScanFlags([]string{"repo/one"})
	if err != nil {
		t.Fatal(err)
	}
	if len(opts.positional) != 1 {
		t.Errorf("expected 1 positional, got %v", opts.positional)
	}
	if opts.verbose {
		t.Error("verbose should default to false")
	}
	if opts.outputDir != "" {
		t.Errorf("outputDir should default empty, got %q", opts.outputDir)
	}
}

func TestParseScanFlagsSourceOptions(t *testing.T) {
	opts, err := parseScanFlags([]string{
		"repo/one",
		"--ext", ".go,.html",
		"--exclude-dir", "tmp,vendor",
		"--config", "configs/custom.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	if opts.extOverride != ".go,.html" {
		t.Errorf("unexpected ext override: %q", opts.extOverride)
	}
	if opts.excludeOverride != "tmp,vendor" {
		t.Errorf("unexpected exclude override: %q", opts.excludeOverride)
	}
	if opts.configPath != "configs/custom.json" {
		t.Errorf("unexpected config path: %q", opts.configPath)
	}
}

func TestParseScanFlagsHelp(t *testing.T) {
	_, err := parseScanFlags([]string{"--help"})
	if _, ok := err.(errHelp); !ok {
		t.Errorf("expected errHelp, got %v", err)
	}
}

func TestParseScanFlagsUnknown(t *testing.T) {
	if _, err := parseScanFlags([]string{"--bogus"}); err == nil {
		t.Error("expected error for unknown flag")
	}
}

func TestParseScanFlagsMissingValue(t *testing.T) {
	if _, err := parseScanFlags([]string{"--input"}); err == nil {
		t.Error("expected error for missing flag value")
	}
}
