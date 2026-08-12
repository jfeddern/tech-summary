// ABOUTME: Tests for the crawler service that fans out across configured sources
// ABOUTME: Verifies sources are fetched in parallel and failures stay isolated

package crawler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jfeddern/tech-summary/pkg/config"
)

const sourceDelay = 400 * time.Millisecond

func serveSlowFeed(t *testing.T, title string) string {
	t.Helper()
	body := fmt.Sprintf(`<?xml version="1.0"?>
		<rss version="2.0"><channel><title>%s</title>
		<item><title>%s</title><link>https://example.com/%s</link>
		<description>News about %s</description></item>
		</channel></rss>`, title, title, title, title)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(sourceDelay)
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestFetchAllFetchesSourcesInParallel(t *testing.T) {
	sources := []config.Source{
		{Name: "one", Type: config.RSSFeed, URL: serveSlowFeed(t, "one")},
		{Name: "two", Type: config.RSSFeed, URL: serveSlowFeed(t, "two")},
		{Name: "three", Type: config.RSSFeed, URL: serveSlowFeed(t, "three")},
	}

	start := time.Now()
	items, err := New().FetchAll(context.Background(), sources)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if elapsed >= time.Duration(len(sources))*sourceDelay {
		t.Errorf("sources appear to be fetched sequentially: took %v for %d sources", elapsed, len(sources))
	}
}

func TestFetchAllKeepsSourceOrder(t *testing.T) {
	sources := []config.Source{
		{Name: "one", Type: config.RSSFeed, URL: serveSlowFeed(t, "one")},
		{Name: "two", Type: config.RSSFeed, URL: serveSlowFeed(t, "two")},
		{Name: "three", Type: config.RSSFeed, URL: serveSlowFeed(t, "three")},
	}

	items, err := New().FetchAll(context.Background(), sources)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}

	for i, want := range []string{"one", "two", "three"} {
		if items[i].Source != want {
			t.Errorf("item %d: expected source %q, got %q", i, want, items[i].Source)
		}
	}
}

func TestFetchAllAppliesSourceFilters(t *testing.T) {
	body := `<?xml version="1.0"?>
		<rss version="2.0"><channel><title>news</title>
		<item><title>Amazon EKS adds a thing</title><link>https://example.com/1</link></item>
		<item><title>Amazon Connect adds a thing</title><link>https://example.com/2</link></item>
		<item><title>Amazon EKS preview feature</title><link>https://example.com/3</link></item>
		</channel></rss>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	sources := []config.Source{{
		Name:    "aws",
		Type:    config.RSSFeed,
		URL:     server.URL,
		Include: []string{"eks"},
		Exclude: []string{"preview"},
	}}

	items, err := New().FetchAll(context.Background(), sources)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item to survive filtering, got %d", len(items))
	}
	if items[0].Title != "Amazon EKS adds a thing" {
		t.Errorf("unexpected item kept: %q", items[0].Title)
	}
}

func TestFetchAllContinuesAfterFailingSource(t *testing.T) {
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	t.Cleanup(broken.Close)

	sources := []config.Source{
		{Name: "broken", Type: config.RSSFeed, URL: broken.URL},
		{Name: "working", Type: config.RSSFeed, URL: serveSlowFeed(t, "working")},
	}

	items, err := New().FetchAll(context.Background(), sources)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item from the working source, got %d", len(items))
	}
	if items[0].Source != "working" {
		t.Errorf("expected item from working source, got %q", items[0].Source)
	}
}

func TestFetchSourceReportsKeptAndDroppedItems(t *testing.T) {
	body := `<?xml version="1.0"?>
		<rss version="2.0"><channel><title>news</title>
		<item><title>Amazon EKS adds a thing</title><link>https://example.com/1</link></item>
		<item><title>Amazon Connect adds a thing</title><link>https://example.com/2</link></item>
		<item><title>Amazon EKS preview feature</title><link>https://example.com/3</link></item>
		</channel></rss>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	source := config.Source{
		Name:    "aws",
		Type:    config.RSSFeed,
		URL:     server.URL,
		Include: []string{"eks"},
		Exclude: []string{"preview"},
	}

	kept, dropped, err := New().FetchSource(context.Background(), source)
	if err != nil {
		t.Fatalf("FetchSource failed: %v", err)
	}

	if len(kept) != 1 || kept[0].Title != "Amazon EKS adds a thing" {
		t.Errorf("unexpected kept items: %+v", kept)
	}
	if len(dropped) != 2 {
		t.Fatalf("expected 2 dropped items, got %d", len(dropped))
	}
	if dropped[0].Title != "Amazon Connect adds a thing" || dropped[1].Title != "Amazon EKS preview feature" {
		t.Errorf("unexpected dropped items: %+v", dropped)
	}
}

func TestFetchSourceRejectsUnknownSourceType(t *testing.T) {
	_, _, err := New().FetchSource(context.Background(), config.Source{Name: "odd", Type: "carrier_pigeon"})
	if err == nil {
		t.Fatal("expected an error for an unsupported source type")
	}
}
