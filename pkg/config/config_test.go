// ABOUTME: Tests for loading and validating source configuration
// ABOUTME: Covers required fields, source types and keyword pattern syntax

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	return path
}

func TestLoadReadsKeywordFilters(t *testing.T) {
	path := writeConfig(t, `
sources:
  - name: "aws-whats-new"
    type: "rss_feed"
    url: "https://example.com/feed"
    include:
      - "eks"
      - "lambda"
    exclude:
      - "preview"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	source := cfg.Sources[0]
	if len(source.Include) != 2 || source.Include[0] != "eks" {
		t.Errorf("unexpected include patterns: %v", source.Include)
	}
	if len(source.Exclude) != 1 || source.Exclude[0] != "preview" {
		t.Errorf("unexpected exclude patterns: %v", source.Exclude)
	}
}

func TestLoadRejectsInvalidKeywordPattern(t *testing.T) {
	path := writeConfig(t, `
sources:
  - name: "broken"
    type: "rss_feed"
    url: "https://example.com/feed"
    include:
      - "[unclosed"
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected Load to reject an invalid pattern")
	}
	if !strings.Contains(err.Error(), "broken") {
		t.Errorf("expected the source name in the error, got: %v", err)
	}
}

func TestLoadRejectsMissingURL(t *testing.T) {
	path := writeConfig(t, `
sources:
  - name: "no-url"
    type: "rss_feed"
`)

	if _, err := Load(path); err == nil {
		t.Fatal("expected Load to reject a source without a URL")
	}
}

func TestLoadRejectsUnknownSourceType(t *testing.T) {
	path := writeConfig(t, `
sources:
  - name: "odd"
    type: "carrier_pigeon"
    url: "https://example.com"
`)

	if _, err := Load(path); err == nil {
		t.Fatal("expected Load to reject an unknown source type")
	}
}

func TestFindSourceByName(t *testing.T) {
	path := writeConfig(t, `
sources:
  - name: "go-blog"
    type: "rss_feed"
    url: "https://go.dev/blog/feed.atom"
  - name: "docker-blog"
    type: "rss_feed"
    url: "https://www.docker.com/blog/feed/"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	source, found := cfg.FindSource("docker-blog")
	if !found {
		t.Fatal("expected to find docker-blog")
	}
	if source.URL != "https://www.docker.com/blog/feed/" {
		t.Errorf("found the wrong source: %+v", source)
	}

	if _, found := cfg.FindSource("nope"); found {
		t.Error("expected no match for an unknown source name")
	}
}

func TestSourceNamesListsEveryConfiguredSource(t *testing.T) {
	path := writeConfig(t, `
sources:
  - name: "go-blog"
    type: "rss_feed"
    url: "https://go.dev/blog/feed.atom"
  - name: "docker-blog"
    type: "rss_feed"
    url: "https://www.docker.com/blog/feed/"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	names := cfg.SourceNames()
	if len(names) != 2 || names[0] != "go-blog" || names[1] != "docker-blog" {
		t.Errorf("unexpected source names: %v", names)
	}
}
