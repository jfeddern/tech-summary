# Tech Summary

A CLI tool for fetching and summarizing technology announcements from various sources.

- Fetch from GitHub releases, RSS/Atom feeds, and generic web pages with CSS selectors
- Narrow busy sources with per-source keyword filters and a `--since` time window
- Console or JSON output, newest first across all sources
- Duplicate detection, so a daily run only shows what is new
- Concurrent fetching, and one failing source never stops the rest

## Quick Start

Build the application:

```bash
go build -o tech-summary ./cmd/tech-summary
```

Copy the example configuration and edit it to taste:

```bash
cp examples/config.yaml config.yaml
```

Run it:

```bash
./tech-summary run
```

```
Loaded configuration with 3 sources
Fetching items from sources...
Fetched 10 items from github-changelog
Fetched 3 items from kubernetes
Fetched 10 items from go-blog
Found 23 items

=== Tech News Summary ===

📰 **Agent Plugins 1.0 in VS Code, Copilot CLI, and the Copilot app** (github-changelog)
   You can now build a plugin once and use it across all compatible agent clients...
   🔗 https://github.blog/changelog/2026-08-12-agent-plugins-1-0-in-vs-code-copilot-cli-and-the-copilot-app
   📅 2026-08-12T18:39:11Z

📰 **Rule insights for organizations in public preview** (github-changelog)
   The rule insights dashboard is now in public preview at the organization level...
   🔗 https://github.blog/changelog/2026-08-12-rule-insights-for-organizations-in-public-preview
   📅 2026-08-12T18:30:28Z
```

## Configuration

Sources live in `config.yaml`:

```yaml
sources:
  - name: "kubernetes"
    type: "github_releases"
    url: "https://github.com/kubernetes/kubernetes/releases"

  - name: "go-blog"
    type: "rss_feed"
    url: "https://go.dev/blog/feed.atom"

  - name: "github-changelog"
    type: "rss_feed"
    url: "https://github.blog/changelog/feed/"
```

### Source Types

| Type | Description |
| --- | --- |
| `github_releases` | GitHub repository releases. Drafts and prereleases are skipped |
| `rss_feed` | RSS feeds |
| `atom_feed` | Atom feeds |
| `web_page` | Generic web pages. Requires a `selector` |

A `web_page` source needs a CSS selector matching each item on the page:

```yaml
  - name: "example-changelog"
    type: "web_page"
    url: "https://example.com/changelog/"
    selector: ".changelog-item"
```

Prefer a feed when the site offers one — selectors break whenever the page markup changes.

### Keyword Filters

Busy sources can be narrowed per source with `include` and `exclude`:

```yaml
  - name: "aws-whats-new"
    type: "rss_feed"
    url: "https://aws.amazon.com/about-aws/whats-new/recent/feed/"
    include:
      - "eks"
      - "kubernetes"
      - "lambda"
    exclude:
      - "preview"
```

- An item is kept when it matches **any** `include` pattern. With no `include`, everything is kept.
- An item is dropped when it matches **any** `exclude` pattern, even if an `include` matched it.
- Patterns are matched against the title and the summary, ignoring case.
- Patterns are regular expressions, so `v1\.3[0-9]\.0$` works as well as a plain word. Invalid patterns are reported when the config loads.

Filtered items are never recorded as seen, so widening a filter later brings the older items back.

## Usage

```
tech-summary run                  Fetch and show new items
tech-summary test <source-name>   Inspect what a single source returns
```

| Flag | Description |
| --- | --- |
| `-c`, `--config` | Config file path (default `config.yaml`) |
| `--since` | Only show items published within a window, e.g. `24h`, `168h` for a week |
| `--format` | `console` (default) or `json` |
| `--force` | Show all items, bypassing duplicate detection |

### Time Windows and JSON

```bash
./tech-summary run --since 24h
./tech-summary run --since 24h --format json | jq -r '.[] | "\(.published_at) \(.title)"'
```

Progress messages go to stderr and results to stdout, so `--format json` pipes cleanly.

### Inspecting a Single Source

When a source returns nothing, or a keyword filter drops more than you expected:

```bash
./tech-summary test github-changelog
```

It fetches that one source and prints what it produced, listing kept items and the ones
its filters dropped separately. Nothing is recorded as seen, so it can be run repeatedly
while tuning a selector or a filter.

### GitHub Rate Limits

Unauthenticated GitHub API requests share a low hourly limit per IP address, which shows
up as `github_releases` sources returning nothing. Set `GITHUB_TOKEN` to authenticate:

```bash
export GITHUB_TOKEN="ghp_..."
```

## How It Works

- **Duplicate detection**: `.tech-summary-seen.json` tracks seen items by URL, falling back to a title hash, and forgets them after 30 days. Items are recorded only after they have been shown, so a failed run reports them again.
- **Ordering**: items are shown newest first across all sources. Items without a date sort last, and are always kept by `--since` since there is no evidence they fall outside the window.
- **Publish dates**: taken from the source. Scraped pages without a date in their markup show no date rather than a guess.
- **Error handling**: a source that fails is reported on stderr and skipped; the remaining sources still produce results.
- **Rate limiting**: the web scraper delays between requests and respects `robots.txt`.
- **Content processing**: HTML is stripped, entities decoded, and summaries truncated at a word boundary.
