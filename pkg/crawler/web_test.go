// ABOUTME: Tests for the web page crawler against local HTTP servers
// ABOUTME: Covers selector isolation between sources and publish date extraction

package crawler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jfeddern/tech-summary/pkg/config"
)

func servePage(t *testing.T, body string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestFetchExtractsItemsForSelector(t *testing.T) {
	url := servePage(t, `<html><body>
		<div class="post"><h2>Alpha</h2><p>About alpha</p><a href="/alpha">read</a></div>
		<div class="post"><h2>Beta</h2><p>About beta</p><a href="/beta">read</a></div>
	</body></html>`)

	crawler := NewWebCrawler()
	items, err := crawler.Fetch(context.Background(), config.Source{
		Name: "posts", Type: config.WebPage, URL: url, Selector: ".post",
	})
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Title != "Alpha" {
		t.Errorf("expected title Alpha, got %q", items[0].Title)
	}
	if items[0].URL != url+"/alpha" {
		t.Errorf("expected resolved item URL, got %q", items[0].URL)
	}
}

func TestFetchKeepsSourcesIsolated(t *testing.T) {
	first := servePage(t, `<html><body>
		<div class="post"><h2>Alpha</h2></div>
	</body></html>`)
	second := servePage(t, `<html><body>
		<div class="post">Should not be collected</div>
		<div class="entry"><h2>Gamma</h2></div>
	</body></html>`)

	crawler := NewWebCrawler()
	if _, err := crawler.Fetch(context.Background(), config.Source{
		Name: "first", Type: config.WebPage, URL: first, Selector: ".post",
	}); err != nil {
		t.Fatalf("first Fetch failed: %v", err)
	}

	items, err := crawler.Fetch(context.Background(), config.Source{
		Name: "second", Type: config.WebPage, URL: second, Selector: ".entry",
	})
	if err != nil {
		t.Fatalf("second Fetch failed: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item from second source, got %d", len(items))
	}
	if items[0].Title != "Gamma" {
		t.Errorf("expected title Gamma, got %q", items[0].Title)
	}
	if items[0].Source != "second" {
		t.Errorf("expected source second, got %q", items[0].Source)
	}
}

func TestFetchReadsPublishDateFromMarkup(t *testing.T) {
	url := servePage(t, `<html><body>
		<div class="post"><h2>Alpha</h2><time datetime="2026-03-04T09:30:00Z">March 4</time></div>
	</body></html>`)

	crawler := NewWebCrawler()
	items, err := crawler.Fetch(context.Background(), config.Source{
		Name: "posts", Type: config.WebPage, URL: url, Selector: ".post",
	})
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	want := time.Date(2026, 3, 4, 9, 30, 0, 0, time.UTC)
	if !items[0].PublishedAt.Equal(want) {
		t.Errorf("expected publish date %s, got %s", want, items[0].PublishedAt)
	}
}

func TestFetchLeavesPublishDateEmptyWhenMarkupHasNone(t *testing.T) {
	url := servePage(t, `<html><body>
		<div class="post"><h2>Alpha</h2></div>
	</body></html>`)

	crawler := NewWebCrawler()
	items, err := crawler.Fetch(context.Background(), config.Source{
		Name: "posts", Type: config.WebPage, URL: url, Selector: ".post",
	})
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	if !items[0].PublishedAt.IsZero() {
		t.Errorf("expected no publish date, got %s", items[0].PublishedAt)
	}
}
