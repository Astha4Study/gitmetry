package metrics

import "time"

// Report is the exported representation of a single analyzed repository.
// Field values are flattened to strings so that CSV and JSON serialization
// share a single schema.
type Report struct {
	RepositoryName           string `json:"repository_name"`
	RepositoryURL            string `json:"repository_url"`
	TotalCommits             int    `json:"total_commits"`
	NumberOfContributors     int    `json:"number_of_contributors"`
	EligibleSourceLOC        int    `json:"eligible_source_loc"`
	TotalMergedPRs           int    `json:"total_merged_prs"`
	FirstCommitDate          string `json:"first_commit_date"`
	LastCommitDate           string `json:"last_commit_date"`
	ActivitySpanDays         int    `json:"activity_span_days"`
	AnalysisTimestamp        string `json:"analysis_timestamp"`
	AnalysisStatus           string `json:"analysis_status"`
	MetricStatusCommits      string `json:"metric_status_commits"`
	MetricStatusContributors string `json:"metric_status_contributors"`
	MetricStatusLOC          string `json:"metric_status_loc"`
	MetricStatusMergedPRs    string `json:"metric_status_merged_prs"`
	MetricStatusActivity     string `json:"metric_status_activity"`
	AnalysisMessage          string `json:"analysis_message"`
}

// ToReport converts a ResourceMetrics into a Report for export.
func (m *ResourceMetrics) ToReport() Report {
	r := Report{
		RepositoryName:           m.RepositoryName,
		RepositoryURL:            m.RepositoryURL,
		TotalCommits:             m.TotalCommits,
		NumberOfContributors:     m.NumberOfContributors,
		EligibleSourceLOC:        m.EligibleSourceLOC,
		TotalMergedPRs:           m.TotalMergedPRs,
		ActivitySpanDays:         m.ActivitySpanDays,
		AnalysisTimestamp:        m.AnalysisTimestamp.Format(time.RFC3339),
		AnalysisStatus:           string(m.AnalysisStatus),
		MetricStatusCommits:      string(m.TotalCommitsStatus),
		MetricStatusContributors: string(m.ContributorsStatus),
		MetricStatusLOC:          string(m.LOCStatus),
		MetricStatusMergedPRs:    string(m.MergedPRsStatus),
		MetricStatusActivity:     string(m.ActivitySpanStatus),
		AnalysisMessage:          m.AnalysisMessage,
	}
	if m.FirstCommitDate != nil {
		r.FirstCommitDate = m.FirstCommitDate.Format("2006-01-02")
	}
	if m.LastCommitDate != nil {
		r.LastCommitDate = m.LastCommitDate.Format("2006-01-02")
	}
	return r
}
