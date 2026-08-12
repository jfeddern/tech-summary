// ABOUTME: Tests for duplicate detection and its commit semantics
// ABOUTME: Verifies items are only remembered once delivery has succeeded

package internal

import (
	"os"
	"testing"

	"github.com/jfeddern/tech-summary/pkg/crawler"
)

func TestFilterNewReturnsUnseenItems(t *testing.T) {
	t.Chdir(t.TempDir())

	items := []crawler.Item{
		{Title: "First", URL: "https://example.com/1"},
		{Title: "Second", URL: "https://example.com/2"},
	}

	filter := NewDuplicateFilter()
	got := filter.FilterNew(items)

	if len(got) != 2 {
		t.Fatalf("expected 2 new items, got %d", len(got))
	}
}

func TestFilterNewDoesNotPersistUntilCommit(t *testing.T) {
	t.Chdir(t.TempDir())

	items := []crawler.Item{{Title: "First", URL: "https://example.com/1"}}

	NewDuplicateFilter().FilterNew(items)

	if _, err := os.Stat(seenItemsFile); !os.IsNotExist(err) {
		t.Fatalf("expected no seen-items file before Commit, stat err = %v", err)
	}

	// A later run must still see the item as new, since delivery never succeeded.
	got := NewDuplicateFilter().FilterNew(items)
	if len(got) != 1 {
		t.Fatalf("expected item to still be new after uncommitted run, got %d items", len(got))
	}
}

func TestCommitPersistsFilteredItems(t *testing.T) {
	t.Chdir(t.TempDir())

	items := []crawler.Item{{Title: "First", URL: "https://example.com/1"}}

	filter := NewDuplicateFilter()
	filter.FilterNew(items)
	if err := filter.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	got := NewDuplicateFilter().FilterNew(items)
	if len(got) != 0 {
		t.Fatalf("expected committed item to be filtered out, got %d items", len(got))
	}
}

func TestFilterNewFallsBackToTitleForItemsWithoutURL(t *testing.T) {
	t.Chdir(t.TempDir())

	items := []crawler.Item{{Title: "No link here"}}

	filter := NewDuplicateFilter()
	filter.FilterNew(items)
	if err := filter.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	got := NewDuplicateFilter().FilterNew(items)
	if len(got) != 0 {
		t.Fatalf("expected item keyed by title to be filtered out, got %d items", len(got))
	}
}
