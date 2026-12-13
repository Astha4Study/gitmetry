// Package github implements a lightweight GitHub REST API client using only
// the Go standard library. It supports repository metadata and merged pull
// request retrieval with pagination, rate-limit awareness, retries, and
// request timeouts.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	apiBaseURL = "https://api.github.com"
	// userAgent identifies Gitmetry in API requests.
	userAgent = "Gitmetry/1.0.0"
	// maxRetries is the number of retries for transient failures.
	maxRetries = 3
	// retryBaseDelay is the initial backoff before a retry.
	retryBaseDelay = 500 * time.Millisecond
)

// Client is a minimal GitHub API client.
type Client struct {
	token   string
	http    *http.Client
	baseURL string
	perPage int
}

// NewClient creates a new GitHub API client using the given token. If token
// is empty the client will make unauthenticated requests.
func NewClient(token string) *Client {
	return &Client{
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
		baseURL: apiBaseURL,
		perPage: 100,
	}
}

// Repository holds the metadata returned by the GitHub Repository API.
type Repository struct {
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
	Private  bool   `json:"private"`
	Archived bool   `json:"archived"`
}

// PullRequest is a minimal pull request representation.
type PullRequest struct {
	Number    int    `json:"number"`
	MergedAt  string `json:"merged_at"`
	State     string `json:"state"`
	CreatedAt string `json:"created_at"`
}

// IsMerged reports whether the pull request has been merged. GitHub's REST
// API reports merged PRs as state "closed" with a non-null merged_at
// timestamp; the literal state "merged" is never returned by the list
// endpoint. The state check is kept as a defensive fallback.
func (pr PullRequest) IsMerged() bool {
	return pr.MergedAt != "" || pr.State == "merged"
}

// Token returns the configured GitHub token, or "" for anonymous access.
func (c *Client) Token() string {
	return c.token
}

// GetRepository fetches repository metadata.
func (c *Client) GetRepository(ctx context.Context, repo string) (*Repository, error) {
	var out Repository
	if err := c.do(ctx, "GET", c.baseURL+"/repos/"+repo, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CountMergedPullRequests returns the number of merged pull requests for the
// given repository. It counts PRs whose merged_at timestamp is set (GitHub
// reports these with state "closed", not "merged") and follows pagination
// until the final page.
//
// It deliberately does not stop at the first page with no merged PRs: the
// list endpoint is ordered by creation date, so merged PRs can be interleaved
// with open or closed-but-unmerged PRs on any page.
func (c *Client) CountMergedPullRequests(ctx context.Context, repo string) (int, error) {
	total := 0
	page := 1
	perPage := c.perPage
	if perPage <= 0 {
		perPage = 100
	}

	for {
		var prs []PullRequest
		query := url.Values{}
		// "closed" includes both merged and closed-without-merge PRs, which
		// avoids downloading open PRs that can never be merged.
		query.Set("state", "closed")
		query.Set("per_page", strconv.Itoa(perPage))
		query.Set("page", strconv.Itoa(page))

		u := c.baseURL + "/repos/" + repo + "/pulls?" + query.Encode()
		headers := http.Header{"Accept": {"application/vnd.github+json"}}
		if err := c.do(ctx, "GET", u, headers, nil, &prs); err != nil {
			return total, err
		}

		for _, pr := range prs {
			if pr.IsMerged() {
				total++
			}
		}

		// A short page means this was the last page.
		if len(prs) < perPage {
			break
		}

		page++
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		default:
		}
	}

	return total, nil
}

// User holds identity information for the authenticated (or a public)
// GitHub user.
type User struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	PublicRepos int    `json:"public_repos"`
}

// GetCurrentUser returns the profile of the authenticated token owner.
func (c *Client) GetCurrentUser(ctx context.Context) (*User, error) {
	var u User
	if err := c.do(ctx, "GET", c.baseURL+"/user", nil, nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// ListUserRepos returns the full names of all public repositories owned by
// the given GitHub username. It follows pagination (100 per page).
func (c *Client) ListUserRepos(ctx context.Context, username string) ([]string, error) {
	return c.listRepos(ctx, "users/"+url.PathEscape(username)+"/repos", nil, nil)
}

// ListMyPrivateRepos returns the full names of private repositories owned by
// the authenticated user. Only the /user/repos endpoint exposes private
// repositories (the per-user endpoint returns public ones only), so this
// uses it scoped to repos owned by the token holder.
func (c *Client) ListMyPrivateRepos(ctx context.Context) ([]string, error) {
	q := url.Values{}
	q.Set("visibility", "all")
	q.Set("affiliation", "owner")
	return c.listRepos(ctx, "user/repos", q, func(r Repository) bool { return r.Private })
}

// listRepos is a shared helper for listing repositories from an endpoint. It
// adds optional query parameters and optionally filters results.
func (c *Client) listRepos(ctx context.Context, endpoint string, extra url.Values, keep func(Repository) bool) ([]string, error) {
	var names []string
	page := 1
	const perPage = 100

	for {
		var repos []Repository
		query := url.Values{}
		for k, vs := range extra {
			for _, v := range vs {
				query.Add(k, v)
			}
		}
		query.Set("per_page", strconv.Itoa(perPage))
		query.Set("page", strconv.Itoa(page))
		u := c.baseURL + "/" + endpoint + "?" + query.Encode()
		if err := c.do(ctx, "GET", u, nil, nil, &repos); err != nil {
			return names, err
		}
		for _, r := range repos {
			if r.FullName == "" || (keep != nil && !keep(r)) {
				continue
			}
			names = append(names, r.FullName)
		}
		if len(repos) < perPage {
			break
		}
		page++
		select {
		case <-ctx.Done():
			return names, ctx.Err()
		default:
		}
	}
	return names, nil
}

// do performs an HTTP request with authentication, retries, and rate-limit
// handling. On a 403 due to rate limit it waits for the reset time and
// retries.
func (c *Client) do(ctx context.Context, method, url string, headers http.Header, body io.Reader, out any) error {
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryBaseDelay * time.Duration(1<<(attempt-1))):
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, body)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Accept", "application/vnd.github+json")
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		for k, vs := range headers {
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		// Handle rate limiting.
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			if resetAt := resp.Header.Get("X-RateLimit-Reset"); resetAt != "" {
				if ts, err := strconv.ParseInt(resetAt, 10, 64); err == nil {
					wait := time.Until(time.Unix(ts, 0))
					if wait > 0 && wait < 2*time.Minute && attempt < maxRetries {
						resp.Body.Close()
						select {
						case <-ctx.Done():
							return ctx.Err()
						case <-time.After(wait):
						}
						lastErr = fmt.Errorf("rate limited, waiting %s", wait)
						continue
					}
				}
			}
		}

		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out != nil && len(data) > 0 {
				if err := json.Unmarshal(data, out); err != nil {
					return fmt.Errorf("decode response: %w", err)
				}
			}
			return nil
		}

		// Retry on transient server errors.
		if resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504 {
			lastErr = fmt.Errorf("server error %d", resp.StatusCode)
			continue
		}

		return fmt.Errorf("GitHub API %s %s: %s", method, maskedURL(url), sanitizeError(data))
	}

	return fmt.Errorf("giving up after %d retries: %w", maxRetries, lastErr)
}

// maskedURL removes any query string from a URL for logging purposes.
func maskedURL(raw string) string {
	if idx := strings.IndexByte(raw, '?'); idx >= 0 {
		return raw[:idx]
	}
	return raw
}

// sanitizeError converts an API error payload into a readable message.
func sanitizeError(data []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(data, &e); err == nil && e.Message != "" {
		return e.Message
	}
	return strings.TrimSpace(string(data))
}
