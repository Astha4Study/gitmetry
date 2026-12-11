package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// helper to run a fake GitHub API server.
func newTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	client := NewClient("fake-token")
	client.baseURL = srv.URL
	return client, srv
}

func TestGetRepository(t *testing.T) {
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			t.Errorf("missing auth header")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"full_name":"owner/repo","html_url":"https://github.com/owner/repo","private":false}`)
	})
	defer srv.Close()

	repo, err := client.GetRepository(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if repo.FullName != "owner/repo" {
		t.Errorf("unexpected full name: %s", repo.FullName)
	}
}

func TestCountMergedPullRequestsPagination(t *testing.T) {
	// Simulate multiple pages of PRs, 2 per page, with merged and unmerged
	// entries interleaved. GitHub reports merged PRs as state "closed" with
	// a non-null merged_at timestamp.
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		merged := func(n int) string {
			return fmt.Sprintf(`{"number":%d,"state":"closed","merged_at":"2024-01-01T00:00:00Z"}`, n)
		}
		closed := func(n int) string {
			return fmt.Sprintf(`{"number":%d,"state":"closed","merged_at":null}`, n)
		}
		open := func(n int) string {
			return fmt.Sprintf(`{"number":%d,"state":"open","merged_at":null}`, n)
		}
		switch page {
		case "1":
			fmt.Fprintf(w, "[%s,%s]", merged(1), closed(2))
		case "2":
			fmt.Fprintf(w, "[%s,%s]", open(3), merged(4))
		default:
			fmt.Fprint(w, "[]")
		}
	})
	defer srv.Close()
	client.perPage = 2

	n, err := client.CountMergedPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("expected 2 merged PRs, got %d", n)
	}
}

func TestCountMergedPullRequestsDoesNotStopAtUnmergedPage(t *testing.T) {
	// A page without merged PRs must not terminate pagination; later pages
	// may still contain merged PRs.
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		merged := func(n int) string {
			return fmt.Sprintf(`{"number":%d,"state":"closed","merged_at":"2024-02-01T00:00:00Z"}`, n)
		}
		closed := func(n int) string {
			return fmt.Sprintf(`{"number":%d,"state":"closed","merged_at":null}`, n)
		}
		switch page {
		case "1":
			fmt.Fprintf(w, "[%s,%s]", closed(1), closed(2))
		case "2":
			fmt.Fprintf(w, "[%s,%s]", merged(3), merged(4))
		default:
			fmt.Fprint(w, "[]")
		}
	})
	defer srv.Close()
	client.perPage = 2

	n, err := client.CountMergedPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("expected 2 merged PRs across pages, got %d", n)
	}
}

func TestRateLimitRetry(t *testing.T) {
	calls := 0
	// Use a reset time one second in the future so the client waits briefly
	// then retries.
	reset := time.Now().Add(1 * time.Second).Unix()
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", reset))
			w.WriteHeader(403)
			fmt.Fprint(w, `{"message":"API rate limit exceeded"}`)
			return
		}
		fmt.Fprint(w, `{"full_name":"owner/repo","html_url":"https://github.com/owner/repo"}`)
	})
	defer srv.Close()

	repo, err := client.GetRepository(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if repo.FullName != "owner/repo" {
		t.Errorf("unexpected repo name: %s", repo.FullName)
	}
	if calls < 2 {
		t.Errorf("expected retry, got %d calls", calls)
	}
}

func TestRateLimitNoRetryIfFuture(t *testing.T) {
	// If the rate-limit reset is far in the future, we should not wait.
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Reset", "9999999999")
		w.WriteHeader(403)
		fmt.Fprint(w, `{"message":"API rate limit exceeded"}`)
	})
	defer srv.Close()

	_, err := client.GetRepository(context.Background(), "owner/repo")
	if err == nil {
		t.Error("expected error for rate limit without retry")
	}
	if !strings.Contains(err.Error(), "rate limit") {
		t.Errorf("expected rate limit message, got %v", err)
	}
}

func TestServerErrorRetry(t *testing.T) {
	calls := 0
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(503)
			fmt.Fprint(w, `{"message":"unavailable"}`)
			return
		}
		fmt.Fprint(w, `{"full_name":"owner/repo","html_url":"https://github.com/owner/repo"}`)
	})
	defer srv.Close()

	repo, err := client.GetRepository(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if repo.FullName != "owner/repo" {
		t.Errorf("unexpected repo name: %s", repo.FullName)
	}
}

func TestDecodeError(t *testing.T) {
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		fmt.Fprint(w, `{"message":"Not Found"}`)
	})
	defer srv.Close()

	_, err := client.GetRepository(context.Background(), "missing/repo")
	if err == nil {
		t.Fatal("expected error for 404")
	}
	if !strings.Contains(err.Error(), "Not Found") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestJSONDecode(t *testing.T) {
	var prs []PullRequest
	data := `[{"number":1,"state":"closed","merged_at":"2024-01-01T00:00:00Z"},{"number":2,"state":"closed","merged_at":null}]`
	if err := json.Unmarshal([]byte(data), &prs); err != nil {
		t.Fatal(err)
	}
	if len(prs) != 2 {
		t.Fatalf("expected 2 PRs, got %d", len(prs))
	}
	if !prs[0].IsMerged() {
		t.Error("PR with merged_at should be considered merged")
	}
	if prs[1].IsMerged() {
		t.Error("closed PR without merged_at should not be considered merged")
	}
}
