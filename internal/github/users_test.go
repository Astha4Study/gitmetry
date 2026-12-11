package github

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestListUserReposPagination(t *testing.T) {
	calls := 0
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		perPage := r.URL.Query().Get("per_page")
		page := r.URL.Query().Get("page")
		if perPage != "100" {
			t.Errorf("expected per_page=100, got %s", perPage)
		}
		switch page {
		case "1":
			// Build a full page of 100 repos.
			var body string
			for i := 0; i < 100; i++ {
				if i > 0 {
					body += ","
				}
				body += fmt.Sprintf(`{"full_name":"user/repo%d"}`, i)
			}
			fmt.Fprintf(w, "[%s]", body)
		default:
			fmt.Fprint(w, `[]`)
		}
	})
	defer srv.Close()

	names, err := client.ListUserRepos(context.Background(), "someuser")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 100 {
		t.Errorf("expected 100 repos, got %d", len(names))
	}
	if names[0] != "user/repo0" || names[99] != "user/repo99" {
		t.Errorf("unexpected names: %q ... %q", names[0], names[99])
	}
	if calls < 2 {
		t.Errorf("expected pagination requests, got %d", calls)
	}
}

func TestListUserReposEmpty(t *testing.T) {
	client, srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[]`)
	})
	defer srv.Close()

	names, err := client.ListUserRepos(context.Background(), "emptyuser")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Errorf("expected 0 repos, got %v", names)
	}
}
