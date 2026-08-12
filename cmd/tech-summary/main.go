// ABOUTME: Main entry point for the tech-summary CLI application
// ABOUTME: Sets up Cobra commands and handles command-line argument parsing

package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jfeddern/tech-summary/internal"
	"github.com/jfeddern/tech-summary/pkg/config"
	"github.com/jfeddern/tech-summary/pkg/crawler"
	"github.com/jfeddern/tech-summary/pkg/output"
	"github.com/jfeddern/tech-summary/pkg/processor"
	"github.com/spf13/cobra"
)

const (
	formatConsole = "console"
	formatJSON    = "json"
)

var (
	configFile string
	forceAll   bool
	since      time.Duration
	format     string
)

var rootCmd = &cobra.Command{
	Use:   "tech-summary",
	Short: "A CLI tool for fetching and summarizing tech news",
	Long:  `Tech Summary is a CLI application that fetches technology announcements from various sources and summarizes them on the console.`,
	// main reports errors, so cobra does not print them a second time.
	SilenceErrors: true,
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the tech summary tool",
	Long:  `Fetch and process tech news from configured sources`,
	RunE:  runTechSummary,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "config.yaml", "config file path")
	runCmd.Flags().BoolVar(&forceAll, "force", false, "Show all items, bypassing duplicate detection")
	runCmd.Flags().DurationVar(&since, "since", 0, "Only show items published within this window, e.g. 24h or 168h")
	runCmd.Flags().StringVar(&format, "format", formatConsole, "Output format: console or json")
	rootCmd.AddCommand(runCmd)
}

func runTechSummary(cmd *cobra.Command, args []string) error {
	// Past this point failures are about the run itself, not about how the
	// command was called, so usage would only be noise.
	cmd.SilenceUsage = true

	writer, err := outputWriter(format)
	if err != nil {
		return err
	}

	// Load configuration
	cfg, err := config.Load(configFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Loaded configuration with %d sources\n", len(cfg.Sources))

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Initialize crawler service
	crawlerService := crawler.New()

	// Fetch all items
	fmt.Fprintln(os.Stderr, "Fetching items from sources...")
	items, err := crawlerService.FetchAll(ctx, cfg.Sources)
	if err != nil {
		return fmt.Errorf("failed to fetch items: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Found %d items\n", len(items))

	// Narrow to the requested time window before duplicate detection, so items
	// outside the window are not recorded as seen.
	if since > 0 {
		items = processor.Recent(items, since)
		fmt.Fprintf(os.Stderr, "Found %d items published within %s\n", len(items), since)
	}

	var itemsToProcess []crawler.Item
	var deduper *internal.DuplicateFilter
	if forceAll {
		fmt.Fprintln(os.Stderr, "Force mode: showing all items without duplicate filtering")
		itemsToProcess = items
	} else {
		deduper = internal.NewDuplicateFilter()
		itemsToProcess = deduper.FilterNew(items)
		fmt.Fprintf(os.Stderr, "Found %d new items (filtered %d duplicates)\n", len(itemsToProcess), len(items)-len(itemsToProcess))

		if len(itemsToProcess) == 0 {
			fmt.Fprintln(os.Stderr, "No new items to process")
			return writer.Output(nil)
		}
	}

	// Process items
	processorService := processor.New()
	processedItems, err := processorService.Process(itemsToProcess)
	if err != nil {
		return fmt.Errorf("failed to process items: %w", err)
	}

	// Output results
	if err := writer.Output(processedItems); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	// Only remember items once they have actually been delivered.
	if deduper != nil {
		if err := deduper.Commit(); err != nil {
			return fmt.Errorf("failed to record seen items: %w", err)
		}
	}

	return nil
}

func outputWriter(format string) (output.Writer, error) {
	switch format {
	case formatConsole:
		return output.NewConsoleOutput(os.Stdout), nil
	case formatJSON:
		return output.NewJSONOutput(os.Stdout), nil
	default:
		return nil, fmt.Errorf("unknown format %q: expected %s or %s", format, formatConsole, formatJSON)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
