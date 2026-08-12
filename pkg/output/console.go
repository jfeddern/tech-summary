// ABOUTME: Console output formatter for tech news summaries
// ABOUTME: Provides formatted text output to terminal

package output

import (
	"fmt"
	"io"
	"time"

	"github.com/jfeddern/tech-summary/pkg/processor"
)

type ConsoleOutput struct {
	writer io.Writer
}

func NewConsoleOutput(writer io.Writer) *ConsoleOutput {
	return &ConsoleOutput{writer: writer}
}

func (c *ConsoleOutput) Output(items []processor.ProcessedItem) error {
	fmt.Fprintf(c.writer, "\n=== Tech News Summary ===\n\n")

	for _, item := range items {
		fmt.Fprintf(c.writer, "📰 **%s** (%s)\n", item.Title, item.Source)
		fmt.Fprintf(c.writer, "   %s\n", item.Summary)
		fmt.Fprintf(c.writer, "   🔗 %s\n", item.URL)
		if !item.PublishedAt.IsZero() {
			fmt.Fprintf(c.writer, "   📅 %s\n", item.PublishedAt.UTC().Format(time.RFC3339))
		}
		fmt.Fprintln(c.writer)
	}

	fmt.Fprintf(c.writer, "Total items: %d\n", len(items))
	return nil
}
