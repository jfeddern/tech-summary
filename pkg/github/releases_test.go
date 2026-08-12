// ABOUTME: Tests for the GitHub releases client
// ABOUTME: Covers URL parsing, draft filtering and token authentication

package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// pointClientAt redirects a client at a stand-in for the GitHub API and returns
// the Authorization header that the next request arrives with.
func pointClientAt(t *testing.T, client *Client, body string) *string {
	t.Helper()

	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatalf("failed to parse test server URL: %v", err)
	}
	client.client.BaseURL = baseURL

	return &authorization
}

func TestNewClientReadsTokenFromEnvironment(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "secret-token")

	client := NewClient()
	authorization := pointClientAt(t, client, `[]`)

	if _, err := client.FetchReleases(context.Background(), "owner", "repo", nil); err != nil {
		t.Fatalf("FetchReleases failed: %v", err)
	}

	if *authorization != "Bearer secret-token" {
		t.Errorf("expected bearer token header, got %q", *authorization)
	}
}

func TestNewClientWorksWithoutToken(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")

	client := NewClient()
	authorization := pointClientAt(t, client, `[]`)

	if _, err := client.FetchReleases(context.Background(), "owner", "repo", nil); err != nil {
		t.Fatalf("FetchReleases failed: %v", err)
	}

	if *authorization != "" {
		t.Errorf("expected no Authorization header, got %q", *authorization)
	}
}

func TestFetchReleasesExcludingDraftsFiltersUnstableReleases(t *testing.T) {
	body := `[
		{"tag_name":"v2.0.0","draft":false,"prerelease":false,"html_url":"https://example.com/v2","published_at":"2026-03-04T09:30:00Z"},
		{"tag_name":"v2.1.0-rc1","draft":false,"prerelease":true,"html_url":"https://example.com/rc","published_at":"2026-03-05T09:30:00Z"},
		{"tag_name":"v2.2.0","draft":true,"prerelease":false,"html_url":"https://example.com/draft","published_at":"2026-03-06T09:30:00Z"}
	]`

	client := NewClient()
	pointClientAt(t, client, body)

	releases, err := client.FetchReleasesExcludingDrafts(context.Background(), "owner", "repo", nil)
	if err != nil {
		t.Fatalf("FetchReleasesExcludingDrafts failed: %v", err)
	}

	if len(releases) != 1 {
		t.Fatalf("expected 1 stable release, got %d", len(releases))
	}
	if releases[0].TagName != "v2.0.0" {
		t.Errorf("expected v2.0.0, got %q", releases[0].TagName)
	}
}

func TestParseGitHubURL(t *testing.T) {
	cases := map[string][2]string{
		"https://api.github.com/repos/aws/aws-cli/releases": {"aws", "aws-cli"},
		"https://github.com/kubernetes/kubernetes/releases": {"kubernetes", "kubernetes"},
		"https://github.com/golang/go":                      {"golang", "go"},
	}

	for input, want := range cases {
		owner, repo, err := ParseGitHubURL(input)
		if err != nil {
			t.Errorf("%s: unexpected error %v", input, err)
			continue
		}
		if owner != want[0] || repo != want[1] {
			t.Errorf("%s: expected %s/%s, got %s/%s", input, want[0], want[1], owner, repo)
		}
	}

	if _, _, err := ParseGitHubURL("https://example.com/not/github"); err == nil {
		t.Error("expected an error for a non-GitHub URL")
	}
}
