// ABOUTME: RSS/Atom feed crawler implementation
// ABOUTME: Parses RSS and Atom feeds for content extraction

package crawler

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/jfeddern/tech-summary/pkg/config"
	"github.com/mmcdole/gofeed"
)

type FeedCrawler struct{}

func NewFeedCrawler() *FeedCrawler {
	return &FeedCrawler{}
}

// Fetch parses a feed into items. The parser is built per call because gofeed
// lazily initialises its client and translators, which is unsafe to share
// between the goroutines fetching each source.
func (f *FeedCrawler) Fetch(ctx context.Context, source config.Source) ([]Item, error) {
	feed, err := gofeed.NewParser().ParseURLWithContext(source.URL, ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to parse feed: %w", err)
	}

	var items []Item
	maxItems := 10 // Limit to latest 10 items
	if len(feed.Items) < maxItems {
		maxItems = len(feed.Items)
	}

	for i := 0; i < maxItems; i++ {
		feedItem := feed.Items[i]

		var publishedAt time.Time
		if feedItem.PublishedParsed != nil {
			publishedAt = *feedItem.PublishedParsed
		} else if feedItem.UpdatedParsed != nil {
			publishedAt = *feedItem.UpdatedParsed
		}

		item := Item{
			Title:       cleanText(feedItem.Title),
			Summary:     extractSummary(feedItem),
			URL:         feedItem.Link,
			PublishedAt: publishedAt,
			Source:      source.Name,
		}
		items = append(items, item)
	}

	return items, nil
}

func extractSummary(item *gofeed.Item) string {
	summary := ""

	// Try description first, then content
	if item.Description != "" {
		summary = item.Description
	} else if item.Content != "" {
		summary = item.Content
	} else {
		return "No summary available"
	}

	return cleanText(summary)
}

func cleanText(text string) string {
	if text == "" {
		return ""
	}

	// Decode HTML entities
	text = html.UnescapeString(text)

	// Remove HTML tags
	re := regexp.MustCompile(`<[^>]*>`)
	text = re.ReplaceAllString(text, "")

	// Remove excessive whitespace
	re = regexp.MustCompile(`\s+`)
	text = re.ReplaceAllString(text, " ")

	text = strings.TrimSpace(text)

	// Truncate if too long
	if len(text) > 300 {
		if idx := strings.Index(text[250:300], " "); idx != -1 {
			text = text[:250+idx] + "..."
		} else {
			text = text[:300] + "..."
		}
	}

	return text
}
