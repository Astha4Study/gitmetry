// Package exporter writes analyzed repository metrics to CSV and JSON
// files using the Go standard library.
package exporter

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"

	"gitmetry/internal/metrics"
)

// CSVHeaders defines the column order for the exported CSV file.
var CSVHeaders = []string{
	"repository_name",
	"repository_url",
	"total_commits",
	"number_of_contributors",
	"eligible_source_loc",
	"total_merged_prs",
	"first_commit_date",
	"last_commit_date",
	"activity_span_days",
	"analysis_timestamp",
	"analysis_status",
}

// WriteCSV writes the reports to dir/repository_metrics.csv and returns the
// absolute path of the file so callers can always tell where it landed.
func WriteCSV(dir string, reports []metrics.Report) (string, error) {
	path := filepath.Join(dir, "repository_metrics.csv")

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create csv file: %w", err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write(CSVHeaders); err != nil {
		return "", fmt.Errorf("write csv header: %w", err)
	}

	for _, r := range reports {
		record := []string{
			r.RepositoryName,
			r.RepositoryURL,
			itoa(r.TotalCommits),
			itoa(r.NumberOfContributors),
			itoa(r.EligibleSourceLOC),
			itoa(r.TotalMergedPRs),
			r.FirstCommitDate,
			r.LastCommitDate,
			itoa(r.ActivitySpanDays),
			r.AnalysisTimestamp,
			r.AnalysisStatus,
		}
		if err := w.Write(record); err != nil {
			return "", fmt.Errorf("write csv row: %w", err)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return "", fmt.Errorf("flush csv: %w", err)
	}

	return path, nil
}

// itoa is a small helper converting an int to a base-10 string.
func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}
