// ABOUTME: Tests for the console output format
// ABOUTME: Verifies item rendering and handling of unknown publication dates

package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/jfeddern/tech-summary/pkg/processor"
)

func TestConsoleOutputRendersItem(t *testing.T) {
	items := []processor.ProcessedItem{{
		Title:       "Alpha",
		Summary:     "About alpha",
		URL:         "https://example.com/alpha",
		PublishedAt: time.Date(2026, 3, 4, 9, 30, 0, 0, time.UTC),
		Source:      "example",
	}}

	var buf bytes.Buffer
	if err := NewConsoleOutput(&buf).Output(items); err != nil {
		t.Fatalf("Output failed: %v", err)
	}

	rendered := buf.String()
	for _, want := range []string{"Alpha", "About alpha", "https://example.com/alpha", "2026-03-04T09:30:00Z", "example", "Total items: 1"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, rendered)
		}
	}
}

func TestConsoleOutputSkipsUnknownDate(t *testing.T) {
	items := []processor.ProcessedItem{{Title: "Undated", Source: "example"}}

	var buf bytes.Buffer
	if err := NewConsoleOutput(&buf).Output(items); err != nil {
		t.Fatalf("Output failed: %v", err)
	}

	if strings.Contains(buf.String(), "📅") {
		t.Errorf("expected no date line for an undated item, got:\n%s", buf.String())
	}
}
