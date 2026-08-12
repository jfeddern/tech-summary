// ABOUTME: GitHub releases crawler implementation
// ABOUTME: Fetches latest releases using GitHub API

package crawler

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jfeddern/tech-summary/pkg/config"
	ghclient "github.com/jfeddern/tech-summary/pkg/github"
)

type GitHubCrawler struct {
	client *ghclient.Client
}

func NewGitHubCrawler() *GitHubCrawler {
	return &GitHubCrawler{
		client: ghclient.NewClient(),
	}
}

func (g *GitHubCrawler) Fetch(ctx context.Context, source config.Source) ([]Item, error) {
	owner, repo, err := ghclient.ParseGitHubURL(source.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid GitHub URL: %w", err)
	}

	releases, err := g.client.FetchReleasesExcludingDrafts(ctx, owner, repo, &ghclient.ListOptions{
		Page:    1,
		PerPage: 5,
	})
	if err != nil {
		return nil, err
	}

	var items []Item
	for _, release := range releases {
		item := Item{
			Title:       fmt.Sprintf("%s %s", repo, release.TagName),
			Summary:     sanitizeBody(release.Body),
			URL:         release.URL,
			PublishedAt: release.PublishedAt,
			Source:      source.Name,
		}
		items = append(items, item)
	}

	return items, nil
}

func sanitizeBody(body string) string {
	if body == "" {
		return "No release notes available"
	}

	// Remove markdown headers and excessive whitespace
	body = regexp.MustCompile(`#{1,6}\s*`).ReplaceAllString(body, "")
	body = regexp.MustCompile(`\n\s*\n`).ReplaceAllString(body, "\n")
	body = strings.TrimSpace(body)

	// Truncate if too long
	if len(body) > 300 {
		if idx := strings.Index(body[250:300], " "); idx != -1 {
			body = body[:250+idx] + "..."
		} else {
			body = body[:300] + "..."
		}
	}

	return body
}
