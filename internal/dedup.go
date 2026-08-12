// ABOUTME: Duplicate detection for preventing repeated announcements
// ABOUTME: Tracks seen items by URL and title to avoid duplicates

package internal

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/jfeddern/tech-summary/pkg/crawler"
)

const seenItemsFile = ".tech-summary-seen.json"

type SeenItem struct {
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	FirstSeen time.Time `json:"first_seen"`
}

type DuplicateFilter struct {
	seenItems map[string]SeenItem
}

func NewDuplicateFilter() *DuplicateFilter {
	filter := &DuplicateFilter{
		seenItems: make(map[string]SeenItem),
	}
	filter.loadSeenItems()
	return filter
}

// FilterNew returns the items that have not been seen before. They are only held
// in memory: call Commit once the items have been delivered, so a failed
// delivery does not permanently hide them from the next run.
func (df *DuplicateFilter) FilterNew(items []crawler.Item) []crawler.Item {
	var newItems []crawler.Item

	for _, item := range items {
		key := df.generateKey(item)
		if _, seen := df.seenItems[key]; !seen {
			df.seenItems[key] = SeenItem{
				URL:       item.URL,
				Title:     item.Title,
				FirstSeen: time.Now(),
			}
			newItems = append(newItems, item)
		}
	}

	return newItems
}

// Commit records the filtered items as seen so future runs skip them.
func (df *DuplicateFilter) Commit() error {
	return df.saveSeenItems()
}

func (df *DuplicateFilter) generateKey(item crawler.Item) string {
	// Use URL as primary key, fall back to title hash if URL is missing
	if item.URL != "" {
		return item.URL
	}

	// Generate hash of title for items without URL
	hash := md5.Sum([]byte(item.Title))
	return fmt.Sprintf("title:%x", hash)
}

func (df *DuplicateFilter) loadSeenItems() {
	data, err := os.ReadFile(seenItemsFile)
	if err != nil {
		// File doesn't exist yet, start fresh
		return
	}

	var items []SeenItem
	if err := json.Unmarshal(data, &items); err != nil {
		// Invalid file, start fresh
		return
	}

	// Convert to map and filter old items (older than 30 days)
	cutoff := time.Now().AddDate(0, 0, -30)
	for _, item := range items {
		if item.FirstSeen.After(cutoff) {
			key := item.URL
			if key == "" {
				hash := md5.Sum([]byte(item.Title))
				key = fmt.Sprintf("title:%x", hash)
			}
			df.seenItems[key] = item
		}
	}
}

func (df *DuplicateFilter) saveSeenItems() error {
	var items []SeenItem
	for _, item := range df.seenItems {
		items = append(items, item)
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode seen items: %w", err)
	}

	if err := os.WriteFile(seenItemsFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", seenItemsFile, err)
	}

	return nil
}
