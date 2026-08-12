// ABOUTME: Tests for keyword filtering of fetched items
// ABOUTME: Covers include/exclude matching, precedence and pattern errors

package crawler

import (
	"testing"

	"github.com/jfeddern/tech-summary/pkg/config"
)

// keptItems mirrors how FetchSource selects items, so the tests exercise the
// same decision the crawler makes.
func keptItems(filter *itemFilter, items []Item) []Item {
	var kept []Item
	for _, item := range items {
		if filter.keep(item) {
			kept = append(kept, item)
		}
	}
	return kept
}

func TestFilterKeepsEverythingWithoutPatterns(t *testing.T) {
	filter, err := newItemFilter(config.Source{Name: "any"})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{{Title: "Alpha"}, {Title: "Beta"}}
	if got := keptItems(filter, items); len(got) != 2 {
		t.Fatalf("expected all items kept, got %d", len(got))
	}
}

func TestFilterKeepsOnlyIncludedItems(t *testing.T) {
	filter, err := newItemFilter(config.Source{Name: "aws", Include: []string{"eks", "lambda"}})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{
		{Title: "Amazon EKS adds a thing"},
		{Title: "Amazon Connect adds a thing"},
		{Title: "Something about Lambda"},
	}

	got := keptItems(filter, items)
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d", len(got))
	}
	if got[0].Title != "Amazon EKS adds a thing" || got[1].Title != "Something about Lambda" {
		t.Errorf("unexpected items kept: %+v", got)
	}
}

func TestFilterMatchesSummaryAsWellAsTitle(t *testing.T) {
	filter, err := newItemFilter(config.Source{Name: "aws", Include: []string{"kubernetes"}})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{{Title: "Release notes", Summary: "Improves Kubernetes support"}}
	if got := keptItems(filter, items); len(got) != 1 {
		t.Fatalf("expected summary match to keep the item, got %d items", len(got))
	}
}

func TestFilterDropsExcludedItems(t *testing.T) {
	filter, err := newItemFilter(config.Source{Name: "go", Exclude: []string{"preview", "beta"}})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{
		{Title: "Go 1.30 released"},
		{Title: "Go 1.31 beta available"},
		{Title: "Feature in preview"},
	}

	got := keptItems(filter, items)
	if len(got) != 1 {
		t.Fatalf("expected 1 item, got %d", len(got))
	}
	if got[0].Title != "Go 1.30 released" {
		t.Errorf("unexpected item kept: %q", got[0].Title)
	}
}

func TestFilterExcludeWinsOverInclude(t *testing.T) {
	filter, err := newItemFilter(config.Source{
		Name:    "aws",
		Include: []string{"eks"},
		Exclude: []string{"preview"},
	})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{{Title: "Amazon EKS feature in preview"}}
	if got := keptItems(filter, items); len(got) != 0 {
		t.Fatalf("expected excluded item to be dropped, got %d items", len(got))
	}
}

func TestFilterIgnoresCase(t *testing.T) {
	filter, err := newItemFilter(config.Source{Name: "aws", Include: []string{"eks"}})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{{Title: "Amazon EKS adds a thing"}}
	if got := keptItems(filter, items); len(got) != 1 {
		t.Fatalf("expected case-insensitive match, got %d items", len(got))
	}
}

func TestFilterSupportsRegexPatterns(t *testing.T) {
	filter, err := newItemFilter(config.Source{Name: "k8s", Include: []string{`v1\.3[0-9]\.0$`}})
	if err != nil {
		t.Fatalf("newItemFilter failed: %v", err)
	}

	items := []Item{
		{Title: "kubernetes v1.36.0"},
		{Title: "kubernetes v1.36.3"},
	}

	got := keptItems(filter, items)
	if len(got) != 1 || got[0].Title != "kubernetes v1.36.0" {
		t.Fatalf("expected only the .0 release, got %+v", got)
	}
}

func TestFilterRejectsInvalidPattern(t *testing.T) {
	if _, err := newItemFilter(config.Source{Name: "broken", Include: []string{"[unclosed"}}); err == nil {
		t.Fatal("expected an error for an invalid include pattern")
	}
	if _, err := newItemFilter(config.Source{Name: "broken", Exclude: []string{"*bad"}}); err == nil {
		t.Fatal("expected an error for an invalid exclude pattern")
	}
}
