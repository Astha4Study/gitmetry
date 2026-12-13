// Package git wraps native Git CLI operations used by Gitmetry: cloning
// repositories and extracting commit history and activity metadata.
//
// All functions shell out to the local `git` executable via os/exec, which
// keeps parsing and behavior consistent with the user's installed Git.
package git

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CloneOptions controls how a repository is cloned.
type CloneOptions struct {
	// RepositoryURL is the Git remote URL to clone.
	RepositoryURL string
	// DestinationDir is the directory to clone into.
	DestinationDir string
	// Shallow restricts the clone to a single branch with truncated history.
	Shallow bool
	// Token, when set, authenticates the clone against private repositories.
	Token string
}

// Clone clones the repository at opts.RepositoryURL into
// opts.DestinationDir. By default it performs a full clone (no depth limit)
// so that commit history is complete and reproducible. When opts.Shallow is
// true the clone is truncated and should not be used for metrics that
// require full history.
func Clone(ctx context.Context, opts CloneOptions) error {
	repoURL := opts.RepositoryURL
	if opts.Token != "" {
		var err error
		repoURL, err = withAuth(repoURL, opts.Token)
		if err != nil {
			return err
		}
	}

	args := []string{"clone", "--quiet"}
	if opts.Shallow {
		args = append(args, "--depth", "1")
	}
	args = append(args, repoURL, opts.DestinationDir)

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed: %w: %s", err, strings.TrimSpace(string(out)))
	}

	// Strip the token from the stored remote so it never persists on disk.
	if opts.Token != "" {
		clean := exec.CommandContext(ctx, "git", "-C", opts.DestinationDir, "remote", "set-url", "origin", opts.RepositoryURL)
		if cerr := clean.Run(); cerr != nil {
			return fmt.Errorf("git remote set-url: %w", cerr)
		}
	}
	return nil
}

// withAuth embeds the token into the clone URL using the x-access-token
// username. This is the only reliable way to authenticate private clones
// across Git/GCM versions without triggering an interactive credential
// prompt. The authenticated URL is only used transiently for cloning.
func withAuth(rawURL, token string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse repository URL: %w", err)
	}
	u.User = url.UserPassword("x-access-token", token)
	return u.String(), nil
}

// EnsureFullHistory checks whether the repository at dir has full history.
// It returns an error if the repository is a shallow clone (has a
// .git/shallow file).
func EnsureFullHistory(dir string) error {
	shallowFile := filepath.Join(dir, ".git", "shallow")
	if _, err := os.Stat(shallowFile); err == nil {
		return fmt.Errorf("repository is a shallow clone; full history is not available")
	}
	return nil
}

// IsValidURL reports whether s looks like a Git remote URL or a GitHub
// repository path that can be turned into a clone URL.
func IsValidURL(s string) bool {
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil {
			return false
		}
		if u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "git" {
			return false
		}
		if u.Host == "" {
			return false
		}
		return true
	}
	// owner/repository style path.
	parts := strings.Split(strings.Trim(s, "/"), "/")
	if len(parts) != 2 {
		return false
	}
	if parts[0] == "" || parts[1] == "" {
		return false
	}
	return true
}

// NormalizeRepoPath converts an owner/repository string or a full URL into
// the "owner/repository" form used for GitHub API calls.
func NormalizeRepoPath(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("empty repository identifier")
	}
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil {
			return "", fmt.Errorf("invalid repository URL %q: %w", s, err)
		}
		path := strings.Trim(u.Path, "/")
		parts := strings.Split(path, "/")
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid repository URL %q: missing owner/repository", s)
		}
		repo := parts[0] + "/" + parts[1]
		return strings.TrimSuffix(repo, ".git"), nil
	}
	return strings.TrimSuffix(strings.Trim(s, "/"), ".git"), nil
}

// RepoToURL converts an owner/repository identifier into an HTTPS clone URL.
func RepoToURL(repo string) string {
	return "https://github.com/" + repo + ".git"
}
