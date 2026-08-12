// ABOUTME: Web scraper implementation for generic web pages
// ABOUTME: Uses CSS selectors to extract content from HTML pages

package crawler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/jfeddern/tech-summary/pkg/config"
)

type WebCrawler struct{}

func NewWebCrawler() *WebCrawler {
	return &WebCrawler{}
}

func newCollector() *colly.Collector {
	c := colly.NewCollector()

	// Set reasonable limits and user agent
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 2,
		Delay:       1 * time.Second,
	})
	c.UserAgent = "tech-summary/1.0 (+https://github.com/jfeddern/tech-summary)"

	return c
}

// Fetch scrapes items matching the source selector. Each call gets its own
// collector so selectors and results stay scoped to a single source.
func (w *WebCrawler) Fetch(ctx context.Context, source config.Source) ([]Item, error) {
	if source.Selector == "" {
		return nil, fmt.Errorf("CSS selector is required for web page sources")
	}

	var items []Item
	var scrapeError error

	collector := newCollector()

	collector.OnHTML(source.Selector, func(e *colly.HTMLElement) {
		title := extractTitle(e)
		summary := extractWebSummary(e)
		url := resolveURL(e, source.URL)

		if title != "" {
			item := Item{
				Title:       title,
				Summary:     summary,
				URL:         url,
				PublishedAt: extractPublishedAt(e),
				Source:      source.Name,
			}
			items = append(items, item)
		}
	})

	collector.OnError(func(r *colly.Response, err error) {
		scrapeError = fmt.Errorf("scraping failed: %w", err)
	})

	err := collector.Visit(source.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to visit URL: %w", err)
	}

	if scrapeError != nil {
		return nil, scrapeError
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("no items found with selector: %s", source.Selector)
	}

	// Limit to latest 10 items
	if len(items) > 10 {
		items = items[:10]
	}

	return items, nil
}

func extractTitle(e *colly.HTMLElement) string {
	// Try various title extraction strategies
	selectors := []string{
		"h1", "h2", "h3", ".title", ".heading",
		"[title]", "a", ".link-text",
	}

	for _, selector := range selectors {
		if title := e.ChildText(selector); title != "" {
			return cleanWebText(title)
		}
	}

	// Fallback to element text content
	text := e.Text
	if len(text) > 100 {
		text = text[:100] + "..."
	}
	return cleanWebText(text)
}

func extractWebSummary(e *colly.HTMLElement) string {
	// Try various summary extraction strategies
	selectors := []string{
		".summary", ".description", ".excerpt",
		"p", ".content", ".body",
	}

	for _, selector := range selectors {
		if summary := e.ChildText(selector); summary != "" {
			return cleanWebText(summary)
		}
	}

	// Fallback to element text content
	text := e.Text
	if len(text) > 300 {
		if idx := strings.Index(text[250:300], " "); idx != -1 {
			text = text[:250+idx] + "..."
		} else {
			text = text[:300] + "..."
		}
	}
	return cleanWebText(text)
}

// extractPublishedAt reads the publication date the page itself states. Pages
// that carry no date yield a zero time rather than a guess, so items are never
// presented as more recent than they are.
func extractPublishedAt(e *colly.HTMLElement) time.Time {
	candidates := []string{
		e.ChildAttr("time", "datetime"),
		e.ChildAttr("[datetime]", "datetime"),
		e.ChildText("time"),
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02",
		time.RFC1123Z,
		time.RFC1123,
	}

	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		for _, layout := range layouts {
			if parsed, err := time.Parse(layout, candidate); err == nil {
				return parsed.UTC()
			}
		}
	}

	return time.Time{}
}

func resolveURL(e *colly.HTMLElement, baseURL string) string {
	// Try to find a link within the element
	if link := e.ChildAttr("a", "href"); link != "" {
		return e.Request.AbsoluteURL(link)
	}

	// If no link found, return the base URL
	return baseURL
}

func cleanWebText(text string) string {
	// Remove excessive whitespace and normalize
	text = strings.TrimSpace(text)
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\t", " ")

	// Remove multiple spaces
	for strings.Contains(text, "  ") {
		text = strings.ReplaceAll(text, "  ", " ")
	}

	return text
}
