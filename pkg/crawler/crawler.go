// ABOUTME: Data fetching component for various source types
// ABOUTME: Handles GitHub API, RSS/Atom feeds, and web scraping

package crawler

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jfeddern/tech-summary/pkg/config"
)

type Item struct {
	Title   string
	Summary string
	URL     string
	// PublishedAt is zero when the source states no publication date.
	PublishedAt time.Time
	Source      string
}

type Crawler interface {
	Fetch(ctx context.Context, source config.Source) ([]Item, error)
}

type Service struct {
	githubCrawler Crawler
	feedCrawler   Crawler
	webCrawler    Crawler
}

func New() *Service {
	return &Service{
		githubCrawler: NewGitHubCrawler(),
		feedCrawler:   NewFeedCrawler(),
		webCrawler:    NewWebCrawler(),
	}
}

// FetchAll fetches every source in parallel. A source that fails is reported and
// skipped so the remaining sources still produce results. Items are returned in
// configuration order regardless of which source finishes first.
func (s *Service) FetchAll(ctx context.Context, sources []config.Source) ([]Item, error) {
	itemsPerSource := make([][]Item, len(sources))

	var wg sync.WaitGroup
	var logMu sync.Mutex

	for i, source := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()

			kept, dropped, err := s.FetchSource(ctx, source)

			logMu.Lock()
			defer logMu.Unlock()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to fetch from source %s: %v\n", source.Name, err)
				return
			}

			if len(dropped) > 0 {
				fmt.Fprintf(os.Stderr, "Fetched %d items from %s (%d kept by filters)\n", len(kept)+len(dropped), source.Name, len(kept))
			} else {
				fmt.Fprintf(os.Stderr, "Fetched %d items from %s\n", len(kept), source.Name)
			}
			itemsPerSource[i] = kept
		}()
	}

	wg.Wait()

	var allItems []Item
	for _, items := range itemsPerSource {
		allItems = append(allItems, items...)
	}

	return allItems, nil
}

// FetchSource fetches a single source and splits the result by its keyword
// filters, reporting both the items that survive and the ones filtered out.
func (s *Service) FetchSource(ctx context.Context, source config.Source) (kept, dropped []Item, err error) {
	crawler, err := s.getCrawlerForSource(source)
	if err != nil {
		return nil, nil, err
	}

	filter, err := newItemFilter(source)
	if err != nil {
		return nil, nil, err
	}

	items, err := crawler.Fetch(ctx, source)
	if err != nil {
		return nil, nil, err
	}

	for _, item := range items {
		if filter.keep(item) {
			kept = append(kept, item)
		} else {
			dropped = append(dropped, item)
		}
	}

	return kept, dropped, nil
}

func (s *Service) getCrawlerForSource(source config.Source) (Crawler, error) {
	switch source.Type {
	case config.GitHubReleases:
		return s.githubCrawler, nil
	case config.RSSFeed, config.AtomFeed:
		return s.feedCrawler, nil
	case config.WebPage:
		return s.webCrawler, nil
	default:
		return nil, fmt.Errorf("unsupported source type: %s", source.Type)
	}
}
