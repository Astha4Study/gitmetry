package git

import (
	"context"
	"fmt"
	"time"
)

// ActivitySpan describes the active development window of a repository.
type ActivitySpan struct {
	// FirstCommitDate is the date of the earliest commit.
	FirstCommitDate time.Time
	// LastCommitDate is the date of the most recent commit.
	LastCommitDate time.Time
	// SpanDays is the total number of days between first and last commit
	// (inclusive of both endpoints).
	SpanDays int
	// Years is the human-readable span in years.
	Years int
	// Months is the human-readable span in months.
	Months int
}

// CalculateActivitySpan computes an ActivitySpan from validated first and
// last commit timestamps. It returns an error if the timestamps are invalid
// or if last is earlier than first.
func CalculateActivitySpan(firstStr, lastStr string) (*ActivitySpan, error) {
	first, err := time.Parse(time.RFC3339, firstStr)
	if err != nil {
		return nil, fmt.Errorf("invalid first commit timestamp %q: %w", firstStr, err)
	}
	last, err := time.Parse(time.RFC3339, lastStr)
	if err != nil {
		return nil, fmt.Errorf("invalid last commit timestamp %q: %w", lastStr, err)
	}
	// Reject only a reversed date order. Times within the same calendar day
	// are irrelevant because the span is measured in calendar days.
	if time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC).
		Before(time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC)) {
		return nil, fmt.Errorf("last commit date precedes first commit date")
	}

	// Compare calendar dates, not elapsed hours. The first and last commit
	// dates are what the report displays, so the span must be derived from
	// those same dates; using elapsed hours makes the result depend on the
	// time of day and mixes two different definitions.
	//
	// The span is inclusive: both endpoints count, so a repository whose
	// commits all happened on one day has a span of 1 day, and a history
	// from 2024-11-04 to 2024-11-09 spans 6 calendar days.
	firstDate := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC)
	lastDate := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
	spanDays := int(lastDate.Sub(firstDate).Hours()/24) + 1
	if spanDays < 1 {
		spanDays = 1
	}

	months := (spanDays - 1) / 30
	if months < 0 {
		months = 0
	}

	return &ActivitySpan{
		FirstCommitDate: first,
		LastCommitDate:  last,
		SpanDays:        spanDays,
		Months:          months,
		Years:           months / 12,
	}, nil
}

// FirstAndLastCommitDates is a convenience helper that returns the parsed
// first and last commit times for a repository.
func FirstAndLastCommitDates(ctx context.Context, dir string) (time.Time, time.Time, error) {
	first, last, err := FirstAndLastCommit(ctx, dir)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	f, err := time.Parse(time.RFC3339, first.Timestamp)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid first commit timestamp: %w", err)
	}
	l, err := time.Parse(time.RFC3339, last.Timestamp)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid last commit timestamp: %w", err)
	}
	return f, l, nil
}
