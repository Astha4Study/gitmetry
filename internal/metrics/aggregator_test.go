package metrics

import (
	"testing"
	"time"
)

func TestToReport(t *testing.T) {
	now := time.Now().UTC()
	first := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	m := &ResourceMetrics{
		RepositoryName:       "acme/widgets",
		RepositoryURL:        "https://github.com/acme/widgets",
		TotalCommits:         100,
		TotalCommitsStatus:   MetricOK,
		NumberOfContributors: 5,
		ContributorsStatus:   MetricOK,
		EligibleSourceLOC:    2500,
		LOCStatus:            MetricOK,
		TotalMergedPRs:       30,
		MergedPRsStatus:      MetricOK,
		FirstCommitDate:      &first,
		LastCommitDate:       &last,
		ActivitySpanDays:     32,
		ActivitySpanStatus:   MetricOK,
		AnalysisTimestamp:    now,
		AnalysisStatus:       StatusSuccess,
		AnalysisMessage:      "all metrics collected",
	}

	r := m.ToReport()
	if r.RepositoryName != "acme/widgets" {
		t.Errorf("repository name mismatch: %s", r.RepositoryName)
	}
	if r.TotalCommits != 100 {
		t.Errorf("total commits mismatch: %d", r.TotalCommits)
	}
	if r.FirstCommitDate != "2024-01-01" {
		t.Errorf("first commit date mismatch: %s", r.FirstCommitDate)
	}
	if r.AnalysisStatus != "success" {
		t.Errorf("analysis status mismatch: %s", r.AnalysisStatus)
	}
	if r.ActivitySpanDays != 32 {
		t.Errorf("activity span mismatch: %d", r.ActivitySpanDays)
	}
}

func TestCleanRepoSpec(t *testing.T) {
	spec, err := NewRepoSpec("acme/widgets")
	if err != nil {
		t.Fatal(err)
	}
	if spec.Display != "acme/widgets" {
		t.Errorf("unexpected display: %s", spec.Display)
	}
}
