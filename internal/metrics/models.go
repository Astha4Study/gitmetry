// Package metrics defines the data models shared across the Gitmetry
// pipeline: repository metrics, per-metric status, and analysis states.
package metrics

import "time"

// AnalysisStatus describes the overall outcome of a repository analysis.
type AnalysisStatus string

const (
	// StatusSuccess indicates all metrics were collected successfully.
	StatusSuccess AnalysisStatus = "success"
	// StatusPartial indicates some metrics were collected and some failed.
	StatusPartial AnalysisStatus = "partial"
	// StatusFailure indicates the analysis failed outright.
	StatusFailure AnalysisStatus = "failed"
)

// MetricStatus reports the collection state of a single metric.
type MetricStatus string

const (
	// MetricOK means the metric was collected successfully.
	MetricOK MetricStatus = "ok"
	// MetricFailed means the metric could not be collected.
	MetricFailed MetricStatus = "failed"
	// MetricSkipped means the metric was intentionally skipped.
	MetricSkipped MetricStatus = "skipped"
)

// ResourceMetrics captures the six primary repository metrics together with
// per-metric collection status.
type ResourceMetrics struct {
	// RepositoryName is the full repository name, e.g. "facebook/react".
	RepositoryName string
	// RepositoryURL is the canonical HTTPS repository URL.
	RepositoryURL string

	TotalCommits         int
	TotalCommitsStatus   MetricStatus
	NumberOfContributors int
	ContributorsStatus   MetricStatus
	EligibleSourceLOC    int
	LOCStatus            MetricStatus
	TotalMergedPRs       int
	MergedPRsStatus      MetricStatus
	FirstCommitDate      *time.Time
	LastCommitDate       *time.Time
	ActivitySpanDays     int
	ActivitySpanStatus   MetricStatus
	AnalysisTimestamp    time.Time
	AnalysisStatus       AnalysisStatus
	AnalysisMessage      string
}
