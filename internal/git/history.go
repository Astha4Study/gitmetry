package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// CommitInfo holds the identity and timestamp of a single commit.
type CommitInfo struct {
	AuthorName  string
	AuthorEmail string
	Date        string // ISO-8601 date (YYYY-MM-DD)
	Timestamp   string // full ISO-8601 timestamp
}

// CountCommits returns the total number of commits reachable from HEAD in
// the repository at dir. Merge commits are included, matching the default
// `git rev-list --count HEAD` behaviour.
func CountCommits(ctx context.Context, dir string) (int, error) {
	out, err := runGit(ctx, dir, "rev-list", "--count", "HEAD")
	if err != nil {
		return 0, err
	}
	return parseCount(out)
}

// ListAuthors returns the unique author identities (name <email>) in the
// repository history. Empty or malformed entries are filtered out.
func ListAuthors(ctx context.Context, dir string) ([]CommitInfo, error) {
	out, err := runGit(ctx, dir, "log", "--format=%an%x00%ae%x00%aI")
	if err != nil {
		return nil, err
	}

	var authors []CommitInfo
	seen := map[string]bool{}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) < 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		email := strings.TrimSpace(parts[1])
		if name == "" && email == "" {
			continue
		}
		key := strings.ToLower(name + "|" + email)
		if seen[key] {
			continue
		}
		seen[key] = true
		ci := CommitInfo{AuthorName: name, AuthorEmail: email}
		if len(parts) > 2 {
			ci.Timestamp = parts[2]
			if len(parts[2]) >= 10 {
				ci.Date = parts[2][:10]
			}
		}
		authors = append(authors, ci)
	}
	return authors, nil
}

// FirstAndLastCommit returns the earliest and latest commit author dates in
// the repository's history. Dates are returned in YYYY-MM-DD form along with
// full ISO-8601 timestamps.
//
// It scans all author timestamps and computes the minimum and maximum, which
// is robust regardless of commit ordering, rebases, or timezone offsets.
// (Note: `git log --reverse --max-count=1` is NOT used because --max-count is
// applied before --reverse, so it would return the newest commit, not the
// oldest.)
func FirstAndLastCommit(ctx context.Context, dir string) (first, last CommitInfo, err error) {
	out, err := runGit(ctx, dir, "log", "--format=%aI")
	if err != nil {
		return first, last, err
	}

	var (
		minTime time.Time
		maxTime time.Time
		minStr  string
		maxStr  string
		found   bool
	)

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		t, perr := time.Parse(time.RFC3339, line)
		if perr != nil {
			continue
		}
		if !found {
			minTime, maxTime = t, t
			minStr, maxStr = line, line
			found = true
			continue
		}
		if t.Before(minTime) {
			minTime, minStr = t, line
		}
		if t.After(maxTime) {
			maxTime, maxStr = t, line
		}
	}

	if !found {
		return first, last, fmt.Errorf("no valid commit timestamps found")
	}

	first.Timestamp = minStr
	last.Timestamp = maxStr
	if len(minStr) >= 10 {
		first.Date = minStr[:10]
	}
	if len(maxStr) >= 10 {
		last.Date = maxStr[:10]
	}
	return first, last, nil
}

// runGit executes a git command in the given directory and returns its
// combined output.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	fullArgs := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, "git", fullArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// parseCount parses an integer from a command output line.
func parseCount(out string) (int, error) {
	var n int
	_, err := fmt.Sscanf(strings.TrimSpace(out), "%d", &n)
	if err != nil {
		return 0, fmt.Errorf("unexpected commit count output %q", out)
	}
	return n, nil
}
