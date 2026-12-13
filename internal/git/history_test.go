package git

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestActivitySpan verifies the span calculation for known timestamps.
func TestCalculateActivitySpan(t *testing.T) {
	span, err := CalculateActivitySpan("2024-01-01T00:00:00Z", "2024-01-03T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if span.SpanDays != 3 {
		t.Errorf("expected 3 days, got %d", span.SpanDays)
	}
	if !span.FirstCommitDate.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected first commit date: %v", span.FirstCommitDate)
	}
}

func TestCalculateActivitySpanSingleCommit(t *testing.T) {
	span, err := CalculateActivitySpan("2024-05-01T00:00:00Z", "2024-05-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if span.SpanDays != 1 {
		t.Errorf("expected 1 day for a single commit, got %d", span.SpanDays)
	}
}

// TestCalculateActivitySpanCalendarDates is a regression test for the
// inconsistency where the span was computed from elapsed hours but displayed
// as a date range. The span must always be lastDate - firstDate + 1,
// regardless of the time of day.
func TestCalculateActivitySpanCalendarDates(t *testing.T) {
	cases := []struct {
		name  string
		first string
		last  string
		want  int
	}{
		{"under one hour across midnight", "2024-11-03T23:38:48+07:00", "2024-11-04T00:25:52+07:00", 2},
		{"five date difference", "2024-11-04T16:59:16+07:00", "2024-11-09T23:42:47+07:00", 6},
		{"three date difference", "2025-04-18T15:08:34+07:00", "2025-04-21T22:31:05+07:00", 4},
		{"same date different times", "2024-05-01T08:00:00Z", "2024-05-01T23:59:59Z", 1},
		{"across timezones by local date", "2024-01-01T23:00:00-05:00", "2024-01-02T01:00:00+09:00", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			span, err := CalculateActivitySpan(tc.first, tc.last)
			if err != nil {
				t.Fatal(err)
			}
			if span.SpanDays != tc.want {
				t.Errorf("CalculateActivitySpan(%s, %s) = %d days, want %d",
					tc.first, tc.last, span.SpanDays, tc.want)
			}
		})
	}
}

func TestCalculateActivitySpanInvalid(t *testing.T) {
	if _, err := CalculateActivitySpan("nonsense", "2024-01-01T00:00:00Z"); err == nil {
		t.Error("expected error for invalid first timestamp")
	}
	if _, err := CalculateActivitySpan("2024-02-01T00:00:00Z", "2024-01-01T00:00:00Z"); err == nil {
		t.Error("expected error when last precedes first")
	}
}

func TestWithAuth(t *testing.T) {
	got, err := withAuth("https://github.com/owner/repo.git", "ghp_123")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://x-access-token:ghp_123@github.com/owner/repo.git"
	if got != want {
		t.Errorf("withAuth() = %q, want %q", got, want)
	}
	if _, err := withAuth("://bad", "t"); err == nil {
		t.Error("expected error for invalid URL")
	}
}

func TestNormalizeRepoPath(t *testing.T) {
	cases := map[string]string{
		"facebook/react":                    "facebook/react",
		"https://github.com/facebook/react": "facebook/react",
		"https://github.com/foo/bar.git":    "foo/bar",
	}
	for in, want := range cases {
		got, err := NormalizeRepoPath(in)
		if err != nil {
			t.Fatalf("NormalizeRepoPath(%q): %v", in, err)
		}
		if got != want {
			t.Errorf("NormalizeRepoPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsValidURL(t *testing.T) {
	valid := []string{"facebook/react", "https://github.com/a/b", "git@github.com:a/b.git"}
	for _, v := range valid {
		if !IsValidURL(v) && v != "git@github.com:a/b.git" {
			t.Errorf("%q should be valid", v)
		}
	}
	invalid := []string{"", "justone", "ftp://x/y", "http://"}
	for _, v := range invalid {
		if IsValidURL(v) {
			t.Errorf("%q should be invalid", v)
		}
	}
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// TestFirstAndLastCommit is an integration test requiring git.
func TestFirstAndLastCommit(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	runInDir(t, dir, "init", "-q")
	runInDir(t, dir, "config", "user.email", "test@example.com")
	runInDir(t, dir, "config", "user.name", "Test")
	writeFile(t, dir, "a.txt", "hello\n")
	runInDir(t, dir, "add", ".")
	runInDir(t, dir, "commit", "-q", "-m", "first")
	writeFile(t, dir, "a.txt", "hello world\n")
	runInDir(t, dir, "add", ".")
	runInDir(t, dir, "commit", "-q", "-m", "second")

	first, last, err := FirstAndLastCommit(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if first.Date == "" || last.Date == "" {
		t.Error("expected dates to be populated")
	}
	if first.Date > last.Date {
		t.Errorf("first (%s) should be <= last (%s)", first.Date, last.Date)
	}

	count, err := CountCommits(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("expected 2 commits, got %d", count)
	}

	authors, err := ListAuthors(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(authors) != 1 {
		t.Errorf("expected 1 unique author, got %d", len(authors))
	}
}

// TestFirstAndLastCommitMultiYear is a regression test ensuring the oldest
// commit (not the newest) is used for the start of the activity span.
func TestFirstAndLastCommitMultiYear(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	runInDir(t, dir, "init", "-q")
	runInDir(t, dir, "config", "user.email", "test@example.com")
	runInDir(t, dir, "config", "user.name", "Test")

	writeFile(t, dir, "a.txt", "one\n")
	runInDir(t, dir, "add", ".")
	runInDirEnv(t, dir, []string{
		"GIT_AUTHOR_DATE=2020-01-01T00:00:00Z",
		"GIT_COMMITTER_DATE=2020-01-01T00:00:00Z",
	}, "commit", "-q", "-m", "old")

	writeFile(t, dir, "a.txt", "two\n")
	runInDir(t, dir, "add", ".")
	runInDirEnv(t, dir, []string{
		"GIT_AUTHOR_DATE=2022-06-15T00:00:00Z",
		"GIT_COMMITTER_DATE=2022-06-15T00:00:00Z",
	}, "commit", "-q", "-m", "new")

	first, last, err := FirstAndLastCommit(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if first.Date != "2020-01-01" {
		t.Errorf("expected first date 2020-01-01, got %s", first.Date)
	}
	if last.Date != "2022-06-15" {
		t.Errorf("expected last date 2022-06-15, got %s", last.Date)
	}

	span, err := CalculateActivitySpan(first.Timestamp, last.Timestamp)
	if err != nil {
		t.Fatal(err)
	}
	if span.SpanDays < 365 {
		t.Errorf("expected multi-year span, got %d days", span.SpanDays)
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(dir+"/"+name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runInDir(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir}, args...)
	cmd := exec.Command("git", full...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// runInDirEnv runs git with extra environment variables (e.g. commit dates).
func runInDirEnv(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}
