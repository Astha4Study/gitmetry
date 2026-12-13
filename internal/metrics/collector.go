package metrics

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gitmetry/internal/analyzer"
	"gitmetry/internal/git"
	"gitmetry/internal/github"
)

// RepoSpec identifies a repository to analyze.
type RepoSpec struct {
	// Display is the friendly owner/repository name.
	Display string
	// CloneURL is the URL used to clone.
	CloneURL string
}

// NewRepoSpec normalizes a raw input into a RepoSpec.
func NewRepoSpec(raw string) (RepoSpec, error) {
	if !git.IsValidURL(raw) {
		return RepoSpec{}, fmt.Errorf("invalid repository identifier %q", raw)
	}
	repo, err := git.NormalizeRepoPath(raw)
	if err != nil {
		return RepoSpec{}, err
	}
	return RepoSpec{
		Display:  repo,
		CloneURL: git.RepoToURL(repo),
	}, nil
}

// Collector gathers metrics for a repository using the GitHub API and a
// local clone. It is safe for concurrent use when the worker pool invokes
// Collect on distinct spec with distinct working directories.
type Collector struct {
	GitHub  *github.Client
	WorkDir string // base directory where clones are stored
	// LOCOptions configures source analysis. When the extension or exclusion
	// sets are nil, the analyzer defaults are used.
	LOCOptions analyzer.LOCOptions
	Logger     interface {
		Info(msg string, args ...any)
		Error(msg string, args ...any)
	}
}

// locOptions returns the effective LOC options, falling back to defaults.
func (c *Collector) locOptions() analyzer.LOCOptions {
	opts := c.LOCOptions
	def := analyzer.DefaultLOCOptions()
	if len(opts.Extensions) == 0 {
		opts.Extensions = def.Extensions
	}
	if len(opts.ExcludedDirs) == 0 {
		opts.ExcludedDirs = def.ExcludedDirs
	}
	return opts
}

// Collect runs the full analysis pipeline for one repository and returns
// its metrics. It never returns an error for partial results; instead it
// records statuses on the metrics. It returns an error only for fatal,
// unrecoverable problems.
func (c *Collector) Collect(ctx context.Context, spec RepoSpec) (*ResourceMetrics, error) {
	m := &ResourceMetrics{
		RepositoryName:     spec.Display,
		RepositoryURL:      strings.TrimSuffix(spec.CloneURL, ".git"),
		AnalysisTimestamp:  time.Now().UTC(),
		TotalCommitsStatus: MetricFailed,
		ContributorsStatus: MetricFailed,
		LOCStatus:          MetricFailed,
		MergedPRsStatus:    MetricFailed,
		ActivitySpanStatus: MetricFailed,
	}

	// 1. Retrieve GitHub repository metadata.
	repo, err := c.GitHub.GetRepository(ctx, spec.Display)
	partial := false
	if err != nil {
		m.AnalysisMessage = appendMsg(m.AnalysisMessage, "GitHub metadata", err)
		partial = true
		// Do not abort: local Git analysis may still succeed. The overall
		// status will become partial.
	} else {
		m.RepositoryName = repo.FullName
		if repo.HTMLURL != "" {
			m.RepositoryURL = repo.HTMLURL
		}
	}

	// 2. Clone locally (full history, no shallow).
	cloneDir := filepath.Join(c.WorkDir, sanitizeRepo(spec.Display))
	_ = os.RemoveAll(cloneDir)
	defer os.RemoveAll(cloneDir)

	if c.Logger != nil {
		c.Logger.Info("cloning repository", "repo", spec.Display)
	}
	if err := git.Clone(ctx, git.CloneOptions{
		RepositoryURL:  spec.CloneURL,
		DestinationDir: cloneDir,
		Token:          c.GitHub.Token(),
	}); err != nil {
		m.AnalysisStatus = StatusFailure
		m.AnalysisMessage = "clone: " + err.Error()
		return m, nil
	}

	// 3. Full history check.
	if err := git.EnsureFullHistory(cloneDir); err != nil {
		m.AnalysisStatus = StatusFailure
		m.AnalysisMessage = err.Error()
		return m, nil
	}

	// 4. Total commits.
	if n, err := git.CountCommits(ctx, cloneDir); err == nil {
		m.TotalCommits = n
		m.TotalCommitsStatus = MetricOK
	} else {
		partial = true
		m.TotalCommitsStatus = MetricFailed
		m.AnalysisMessage = appendMsg(m.AnalysisMessage, "commits", err)
	}

	// 5. Contributors.
	if authors, err := git.ListAuthors(ctx, cloneDir); err == nil {
		m.NumberOfContributors = len(authors)
		m.ContributorsStatus = MetricOK
	} else {
		partial = true
		m.ContributorsStatus = MetricFailed
		m.AnalysisMessage = appendMsg(m.AnalysisMessage, "contributors", err)
	}

	// 6. Activity span.
	if first, last, err := git.FirstAndLastCommit(ctx, cloneDir); err == nil {
		if span, err := git.CalculateActivitySpan(first.Timestamp, last.Timestamp); err == nil {
			m.FirstCommitDate = &span.FirstCommitDate
			m.LastCommitDate = &span.LastCommitDate
			m.ActivitySpanDays = span.SpanDays
			m.ActivitySpanStatus = MetricOK
		} else {
			partial = true
			m.ActivitySpanStatus = MetricFailed
			m.AnalysisMessage = appendMsg(m.AnalysisMessage, "activity span", err)
		}
	} else {
		partial = true
		m.ActivitySpanStatus = MetricFailed
		m.AnalysisMessage = appendMsg(m.AnalysisMessage, "activity span", err)
	}

	// 7. Eligible source LOC.
	if loc, err := analyzer.CountLOC(cloneDir, c.locOptions()); err == nil {
		m.EligibleSourceLOC = loc.CodeLines
		m.LOCStatus = MetricOK
	} else {
		partial = true
		m.LOCStatus = MetricFailed
		m.AnalysisMessage = appendMsg(m.AnalysisMessage, "source LOC", err)
	}

	// 8. Merged pull requests.
	if n, err := c.GitHub.CountMergedPullRequests(ctx, spec.Display); err == nil {
		m.TotalMergedPRs = n
		m.MergedPRsStatus = MetricOK
	} else {
		partial = true
		m.MergedPRsStatus = MetricFailed
		m.AnalysisMessage = appendMsg(m.AnalysisMessage, "merged PRs", err)
	}

	// 9. Overall status.
	if partial {
		m.AnalysisStatus = StatusPartial
		if m.AnalysisMessage == "" {
			m.AnalysisMessage = "one or more metrics could not be collected"
		}
	} else {
		m.AnalysisStatus = StatusSuccess
		m.AnalysisMessage = "all metrics collected"
	}

	return m, nil
}

// appendMsg appends a metric collection error to a running message string.
func appendMsg(current, metric string, err error) string {
	if current == "" {
		return fmt.Sprintf("%s: %v", metric, err)
	}
	return current + "; " + fmt.Sprintf("%s: %v", metric, err)
}

// sanitizeRepo converts an owner/repository name into a safe path component.
func sanitizeRepo(repo string) string {
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "?", "_")
	return replacer.Replace(repo)
}
