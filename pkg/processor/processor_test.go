// ABOUTME: Tests for item processing, time windows and ordering
// ABOUTME: Verifies newest-first output and how undated items are treated

package processor

import (
	"strings"
	"testing"
	"time"

	"github.com/jfeddern/tech-summary/pkg/crawler"
)

func TestProcessOrdersNewestFirst(t *testing.T) {
	now := time.Now()
	items := []crawler.Item{
		{Title: "Older", PublishedAt: now.Add(-48 * time.Hour)},
		{Title: "Newest", PublishedAt: now.Add(-1 * time.Hour)},
		{Title: "Middle", PublishedAt: now.Add(-24 * time.Hour)},
	}

	processed, err := New().Process(items)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	for i, want := range []string{"Newest", "Middle", "Older"} {
		if processed[i].Title != want {
			t.Errorf("position %d: expected %q, got %q", i, want, processed[i].Title)
		}
	}
}

func TestProcessPutsUndatedItemsLast(t *testing.T) {
	items := []crawler.Item{
		{Title: "Undated"},
		{Title: "Dated", PublishedAt: time.Now().Add(-72 * time.Hour)},
	}

	processed, err := New().Process(items)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if processed[0].Title != "Dated" || processed[1].Title != "Undated" {
		t.Errorf("expected dated item first, got %q then %q", processed[0].Title, processed[1].Title)
	}
}

func TestProcessKeepsSourceOrderForEqualTimestamps(t *testing.T) {
	stamp := time.Now().Add(-time.Hour)
	items := []crawler.Item{
		{Title: "First", PublishedAt: stamp},
		{Title: "Second", PublishedAt: stamp},
	}

	processed, err := New().Process(items)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if processed[0].Title != "First" || processed[1].Title != "Second" {
		t.Errorf("expected stable order, got %q then %q", processed[0].Title, processed[1].Title)
	}
}

func TestProcessSummarizesLongContent(t *testing.T) {
	items := []crawler.Item{{Title: "Long", Summary: strings.Repeat("word ", 100)}}

	processed, err := New().Process(items)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if !strings.HasSuffix(processed[0].Summary, "...") {
		t.Errorf("expected truncated summary, got %q", processed[0].Summary)
	}
	if len(processed[0].Summary) > 210 {
		t.Errorf("expected summary near 200 chars, got %d", len(processed[0].Summary))
	}
}

func TestRecentKeepsItemsInsideWindow(t *testing.T) {
	now := time.Now()
	items := []crawler.Item{
		{Title: "Fresh", PublishedAt: now.Add(-2 * time.Hour)},
		{Title: "Stale", PublishedAt: now.Add(-48 * time.Hour)},
	}

	got := Recent(items, 24*time.Hour)
	if len(got) != 1 {
		t.Fatalf("expected 1 item inside the window, got %d", len(got))
	}
	if got[0].Title != "Fresh" {
		t.Errorf("expected the fresh item, got %q", got[0].Title)
	}
}

func TestRecentKeepsUndatedItems(t *testing.T) {
	items := []crawler.Item{
		{Title: "Undated"},
		{Title: "Stale", PublishedAt: time.Now().Add(-48 * time.Hour)},
	}

	got := Recent(items, 24*time.Hour)
	if len(got) != 1 || got[0].Title != "Undated" {
		t.Fatalf("expected undated item to survive the window, got %+v", got)
	}
}

func TestRecentWithoutWindowKeepsEverything(t *testing.T) {
	items := []crawler.Item{
		{Title: "Ancient", PublishedAt: time.Now().AddDate(-5, 0, 0)},
		{Title: "Undated"},
	}

	if got := Recent(items, 0); len(got) != 2 {
		t.Fatalf("expected all items without a window, got %d", len(got))
	}
}
