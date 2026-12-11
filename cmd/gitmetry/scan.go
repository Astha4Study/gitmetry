package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"gitmetry/internal/config"
	"gitmetry/internal/exporter"
	"gitmetry/internal/github"
	"gitmetry/internal/metrics"
)

// scanOptions holds parsed flags for the scan command.
type scanOptions struct {
	inputFile       string
	outputDir       string
	format          string
	verbose         bool
	concurrent      int
	extOverride     string
	excludeOverride string
	configPath      string
	positional      []string
}

// cmdScan implements `gitmetry scan`.
func (a *App) cmdScan(args []string) error {
	opts, err := parseScanFlags(args)
	if err != nil {
		if _, ok := err.(errHelp); ok {
			a.cmdHelp()
			return nil
		}
		return err
	}

	// Reload configuration if an explicit config file was provided.
	if opts.configPath != "" {
		a.cfg = config.Load(opts.configPath)
	}

	if opts.inputFile == "" && len(a.scanRepos) == 0 && len(opts.positional) > 0 {
		a.scanRepos = append(a.scanRepos, opts.positional...)
	}
	// Reset accumulated positional repos for the next invocation.
	defer func() { a.scanRepos = nil }()

	if err := config.RequireToken(a.cfg); err != nil {
		return err
	}

	specs, err := resolveSpecs(a.scanRepos, opts.inputFile)
	if err != nil {
		return err
	}
	if len(specs) == 0 {
		return errors.New("no repositories to analyze. Provide a URL/owner-repo or use --input")
	}

	if opts.outputDir == "" {
		opts.outputDir = a.cfg.OutputDir
	}
	if opts.outputDir == "" {
		opts.outputDir = config.Default().OutputDir
	}
	workDir := filepath.Join(opts.outputDir, ".work")

	workers := opts.concurrent
	if workers <= 0 {
		if a.cfg.Workers > 0 {
			workers = a.cfg.Workers
		} else {
			workers = runtime.NumCPU()
		}
	}

	gh := github.NewClient(a.cfg.GitHubToken)
	collector := &metrics.Collector{
		GitHub:     gh,
		WorkDir:    workDir,
		LOCOptions: a.locOptions(opts.extOverride, opts.excludeOverride),
		Logger:     slogAdapter{a: a, verbose: opts.verbose},
	}

	uiInfo(fmt.Sprintf("  Processing %d repositories with %d worker(s)...", len(specs), workers))

	reports, err := runWorkers(a.ctx, collector, specs, workers)
	if err != nil {
		return err
	}

	if opts.format == "" {
		opts.format = "csv"
	}
	path, err := exportReports(opts.outputDir, opts.format, reports)
	if err != nil {
		return err
	}

	a.lastReports = reports
	printSummary(reports)
	uiInfo(fmt.Sprintf("  ✔ Report exported to: %s", path))
	return nil
}

// parseScanFlags parses the scan command flags. It uses a manual parser so
// that flags may appear before or after positional repository arguments
// (the standard flag package stops at the first non-flag token).
func parseScanFlags(args []string) (*scanOptions, error) {
	opts := &scanOptions{}

	i := 0
	nextValue := func(flagName string) (string, error) {
		if i+1 >= len(args) {
			return "", fmt.Errorf("flag --%s requires a value", flagName)
		}
		i++
		return args[i], nil
	}

	for ; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--input":
			v, err := nextValue("input")
			if err != nil {
				return nil, err
			}
			opts.inputFile = v
		case arg == "--output":
			v, err := nextValue("output")
			if err != nil {
				return nil, err
			}
			opts.outputDir = v
		case arg == "--format":
			v, err := nextValue("format")
			if err != nil {
				return nil, err
			}
			opts.format = v
		case arg == "--workers":
			v, err := nextValue("workers")
			if err != nil {
				return nil, err
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("invalid --workers value: %q", v)
			}
			opts.concurrent = n
		case arg == "--ext":
			v, err := nextValue("ext")
			if err != nil {
				return nil, err
			}
			opts.extOverride = v
		case arg == "--exclude-dir":
			v, err := nextValue("exclude-dir")
			if err != nil {
				return nil, err
			}
			opts.excludeOverride = v
		case arg == "--config":
			v, err := nextValue("config")
			if err != nil {
				return nil, err
			}
			opts.configPath = v
		case arg == "--verbose" || arg == "-v":
			opts.verbose = true
		case arg == "--help" || arg == "-h":
			return nil, errHelp{}
		case strings.HasPrefix(arg, "-") && arg != "-":
			return nil, fmt.Errorf("unknown flag: %s", arg)
		default:
			opts.positional = append(opts.positional, arg)
		}
	}

	return opts, nil
}

// errHelp signals that help was requested.
type errHelp struct{}

func (errHelp) Error() string { return "help requested" }

// resolveSpecs builds a list of RepoSpec from positional args and/or an
// input file.
func resolveSpecs(repos []string, inputFile string) ([]metrics.RepoSpec, error) {
	var raw []string
	raw = append(raw, repos...)

	if inputFile != "" {
		data, err := os.ReadFile(inputFile)
		if err != nil {
			return nil, fmt.Errorf("read input file: %w", err)
		}
		lines := strings.Split(string(data), "\n")
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			raw = append(raw, l)
		}
	}

	if len(raw) == 0 {
		return nil, nil
	}

	specs := make([]metrics.RepoSpec, 0, len(raw))
	for _, r := range raw {
		spec, err := metrics.NewRepoSpec(r)
		if err != nil {
			uiWarn(err.Error())
			continue
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// runWorkers processes specs using a worker pool.
func runWorkers(ctx context.Context, collector *metrics.Collector, specs []metrics.RepoSpec, workers int) ([]metrics.Report, error) {
	if workers < 1 {
		workers = 1
	}

	reports := make([]metrics.Report, 0, len(specs))
	var mu sync.Mutex

	jobs := make(chan metrics.RepoSpec)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for spec := range jobs {
				m, err := collector.Collect(ctx, spec)
				if err != nil {
					m = &metrics.ResourceMetrics{
						RepositoryName:  spec.Display,
						RepositoryURL:   strings.TrimSuffix(spec.CloneURL, ".git"),
						AnalysisStatus:  metrics.StatusFailure,
						AnalysisMessage: err.Error(),
					}
				}
				mu.Lock()
				reports = append(reports, m.ToReport())
				mu.Unlock()
			}
		}()
	}

	for _, s := range specs {
		jobs <- s
	}
	close(jobs)
	wg.Wait()

	return reports, nil
}

// exportReports writes reports to the requested format.
func exportReports(dir, format string, reports []metrics.Report) (string, error) {
	switch strings.ToLower(format) {
	case "json":
		return exporter.WriteJSON(dir, reports)
	case "csv", "":
		return exporter.WriteCSV(dir, reports)
	default:
		return "", fmt.Errorf("unknown format: %q (supported: csv, json)", format)
	}
}

type slogAdapter struct {
	a       *App
	verbose bool
}

func (s slogAdapter) Info(msg string, args ...any) {
	if s.verbose {
		uiInfo("  • " + msg)
	}
}
func (s slogAdapter) Error(msg string, args ...any) {
	if s.verbose {
		uiWarn("  " + msg)
	}
}
