// ABOUTME: Content processing and summarization engine
// ABOUTME: Handles time windows, ordering, text summarization and formatting

package processor

import (
	"slices"
	"strings"
	"time"

	"github.com/jfeddern/tech-summary/pkg/crawler"
)

type ProcessedItem struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
	URL     string `json:"url"`
	// PublishedAt is zero when the source states no publication date.
	PublishedAt time.Time `json:"published_at,omitzero"`
	Source      string    `json:"source"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

// Recent keeps the items published within the given window. A zero window keeps
// everything. Items without a publication date are kept, since there is no
// evidence they fall outside the window.
func Recent(items []crawler.Item, window time.Duration) []crawler.Item {
	if window <= 0 {
		return items
	}

	cutoff := time.Now().Add(-window)

	var recent []crawler.Item
	for _, item := range items {
		if item.PublishedAt.IsZero() || item.PublishedAt.After(cutoff) {
			recent = append(recent, item)
		}
	}

	return recent
}

// Process summarizes items and orders them newest first. Items without a
// publication date sort last, and items sharing a timestamp keep the order
// their sources were configured in.
func (s *Service) Process(items []crawler.Item) ([]ProcessedItem, error) {
	var processed []ProcessedItem

	for _, item := range items {
		processedItem := ProcessedItem{
			Title:       item.Title,
			Summary:     s.summarize(item.Summary),
			URL:         item.URL,
			PublishedAt: item.PublishedAt,
			Source:      item.Source,
		}
		processed = append(processed, processedItem)
	}

	slices.SortStableFunc(processed, func(a, b ProcessedItem) int {
		return b.PublishedAt.Compare(a.PublishedAt)
	})

	return processed, nil
}

func (s *Service) summarize(content string) string {
	// Simple summarization: truncate to first 200 characters
	if len(content) <= 200 {
		return content
	}

	truncated := content[:200]

	// Try to break at word boundary
	if lastSpace := strings.LastIndex(truncated, " "); lastSpace > 100 {
		truncated = truncated[:lastSpace]
	}

	return truncated + "..."
}
