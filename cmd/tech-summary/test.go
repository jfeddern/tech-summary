// ABOUTME: Diagnostic command for inspecting what a single source returns
// ABOUTME: Shows fetched items and which ones the source keyword filters drop

package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jfeddern/tech-summary/pkg/config"
	"github.com/jfeddern/tech-summary/pkg/crawler"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test <source-name>",
	Short: "Inspect what a single source returns",
	Long: `Fetch one configured source and print the items it produces, including the
items its keyword filters drop. Nothing is recorded as seen, so this can be run
repeatedly while tuning a selector or a filter.`,
	Args: cobra.ExactArgs(1),
	RunE: runSourceTest,
}

func init() {
	rootCmd.AddCommand(testCmd)
}

func runSourceTest(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	cfg, err := config.Load(configFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	name := args[0]
	source, found := cfg.FindSource(name)
	if !found {
		return fmt.Errorf("no source named %q: configured sources are %s", name, strings.Join(cfg.SourceNames(), ", "))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	describeSource(source)

	kept, dropped, err := crawler.New().FetchSource(ctx, source)
	if err != nil {
		fmt.Printf("Fetch failed. %s\n", troubleshootHint(source))
		return fmt.Errorf("failed to fetch source %s: %w", name, err)
	}

	fmt.Printf("Fetched %d items: %d kept, %d dropped by filters\n", len(kept)+len(dropped), len(kept), len(dropped))

	printItems("kept", kept)
	if len(dropped) > 0 {
		printItems("dropped by filters", dropped)
	}

	if len(kept)+len(dropped) == 0 {
		fmt.Printf("\nThe source returned nothing. %s\n", troubleshootHint(source))
	}

	return nil
}

// troubleshootHint names the usual reason a source of this type comes back
// empty or fails outright.
func troubleshootHint(source config.Source) string {
	switch source.Type {
	case config.WebPage:
		return fmt.Sprintf("Check that the selector %q still matches the page markup.", source.Selector)
	case config.GitHubReleases:
		return "Drafts and prereleases are skipped, and some repositories publish tags without GitHub releases. Set GITHUB_TOKEN if you may have hit the rate limit."
	default:
		return "Check that the feed URL still serves entries."
	}
}

func describeSource(source config.Source) {
	fmt.Printf("Source:  %s (%s)\n", source.Name, source.Type)
	fmt.Printf("URL:     %s\n", source.URL)
	if source.Selector != "" {
		fmt.Printf("Selector: %s\n", source.Selector)
	}
	if len(source.Include) > 0 {
		fmt.Printf("Include: %s\n", strings.Join(source.Include, ", "))
	}
	if len(source.Exclude) > 0 {
		fmt.Printf("Exclude: %s\n", strings.Join(source.Exclude, ", "))
	}
	fmt.Println()
}

func printItems(heading string, items []crawler.Item) {
	if len(items) == 0 {
		return
	}

	fmt.Printf("\n--- %s (%d) ---\n", heading, len(items))
	for i, item := range items {
		fmt.Printf("\n[%d] %s\n", i+1, item.Title)
		fmt.Printf("    URL:       %s\n", item.URL)
		if item.PublishedAt.IsZero() {
			fmt.Printf("    Published: (none stated by the source)\n")
		} else {
			fmt.Printf("    Published: %s\n", item.PublishedAt.UTC().Format(time.RFC3339))
		}
		fmt.Printf("    Summary:   %s\n", item.Summary)
	}
}
