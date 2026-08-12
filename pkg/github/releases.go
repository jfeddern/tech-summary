// ABOUTME: Shared GitHub releases client for fetching repository releases
// ABOUTME: Used by both tech-summary and release-monitor tools

package github

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/google/go-github/v57/github"
)

// Release represents a GitHub release
type Release struct {
	TagName      string
	Name         string
	Body         string
	URL          string
	PublishedAt  time.Time
	IsDraft      bool
	IsPrerelease bool
}

// Client wraps the GitHub API client
type Client struct {
	client *github.Client
}

// NewClient creates a GitHub client, authenticating with GITHUB_TOKEN when it is
// set. Unauthenticated requests share a low hourly rate limit per IP address,
// which shows up as sources returning nothing.
func NewClient() *Client {
	return newClient(os.Getenv("GITHUB_TOKEN"))
}

func newClient(token string) *Client {
	client := github.NewClient(nil)
	if token != "" {
		client = client.WithAuthToken(token)
	}

	return &Client{client: client}
}

// FetchReleases fetches releases for a given owner/repo
func (c *Client) FetchReleases(ctx context.Context, owner, repo string, opts *ListOptions) ([]Release, error) {
	if opts == nil {
		opts = &ListOptions{
			Page:    1,
			PerPage: 10,
		}
	}

	releases, _, err := c.client.Repositories.ListReleases(ctx, owner, repo, &github.ListOptions{
		Page:    opts.Page,
		PerPage: opts.PerPage,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch releases: %w", err)
	}

	var results []Release
	for _, release := range releases {
		r := Release{
			TagName:      release.GetTagName(),
			Name:         release.GetName(),
			Body:         release.GetBody(),
			URL:          release.GetHTMLURL(),
			PublishedAt:  release.GetPublishedAt().Time,
			IsDraft:      release.GetDraft(),
			IsPrerelease: release.GetPrerelease(),
		}
		results = append(results, r)
	}

	return results, nil
}

// FetchReleasesExcludingDrafts fetches only stable releases (no drafts, no prereleases)
func (c *Client) FetchReleasesExcludingDrafts(ctx context.Context, owner, repo string, opts *ListOptions) ([]Release, error) {
	releases, err := c.FetchReleases(ctx, owner, repo, opts)
	if err != nil {
		return nil, err
	}

	var filtered []Release
	for _, release := range releases {
		if !release.IsDraft && !release.IsPrerelease {
			filtered = append(filtered, release)
		}
	}

	return filtered, nil
}

// ListOptions specifies pagination options
type ListOptions struct {
	Page    int
	PerPage int
}

// ParseGitHubURL extracts owner and repo from various GitHub URL formats
func ParseGitHubURL(url string) (owner, repo string, err error) {
	// Support both API URLs and regular GitHub URLs
	patterns := []string{
		`github\.com/repos/([^/]+)/([^/]+)`,    // API URL: /repos/owner/repo
		`github\.com/([^/]+)/([^/]+)/releases`, // Web URL: /owner/repo/releases
		`github\.com/([^/]+)/([^/]+)/?$`,       // Web URL: /owner/repo or /owner/repo/
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(url)
		if len(matches) == 3 {
			return matches[1], matches[2], nil
		}
	}

	return "", "", fmt.Errorf("could not parse GitHub URL: %s", url)
}
