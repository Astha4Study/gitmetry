package exporter

import (
	"os"
	"path/filepath"
	"testing"

	"gitmetry/internal/metrics"
)

func TestWriteCSV(t *testing.T) {
	dir := t.TempDir()
	reports := []metrics.Report{
		{
			RepositoryName:       "owner/repo",
			RepositoryURL:        "https://github.com/owner/repo",
			TotalCommits:         450,
			NumberOfContributors: 8,
			EligibleSourceLOC:    25000,
			TotalMergedPRs:       120,
			FirstCommitDate:      "2024-01-01",
			LastCommitDate:       "2026-01-01",
			ActivitySpanDays:     731,
			AnalysisTimestamp:    "2026-12-11T10:00:00Z",
			AnalysisStatus:       "success",
		},
	}

	path, err := WriteCSV(dir, reports)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "repository_metrics.csv" {
		t.Errorf("unexpected file name: %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, want := range []string{
		"repository_name", "repository_url", "total_commits", "number_of_contributors",
		"eligible_source_loc", "total_merged_prs", "first_commit_date", "last_commit_date",
		"activity_span_days", "analysis_timestamp", "analysis_status",
		"owner/repo", "450", "8", "25000", "120", "731",
	} {
		if !contains(content, want) {
			t.Errorf("CSV missing %q", want)
		}
	}
}

func TestWriteJSON(t *testing.T) {
	dir := t.TempDir()
	reports := []metrics.Report{
		{RepositoryName: "a/b", AnalysisStatus: "success"},
	}
	path, err := WriteJSON(dir, reports)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(data), `"repositories"`) {
		t.Error("JSON missing repositories key")
	}
	if !contains(string(data), `"a/b"`) {
		t.Error("JSON missing repository name")
	}
	if !contains(string(data), `"repository_name"`) {
		t.Error("JSON should use snake_case keys")
	}
	if !contains(string(data), `"analysis_status"`) {
		t.Error("JSON should expose analysis_status")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
