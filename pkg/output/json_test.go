// ABOUTME: Tests for the JSON output format
// ABOUTME: Verifies machine-readable shape and omission of unknown dates

package output

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/jfeddern/tech-summary/pkg/processor"
)

func TestJSONOutputWritesItemArray(t *testing.T) {
	published := time.Date(2026, 3, 4, 9, 30, 0, 0, time.UTC)
	items := []processor.ProcessedItem{{
		Title:       "Alpha",
		Summary:     "About alpha",
		URL:         "https://example.com/alpha",
		PublishedAt: published,
		Source:      "example",
	}}

	var buf bytes.Buffer
	if err := NewJSONOutput(&buf).Output(items); err != nil {
		t.Fatalf("Output failed: %v", err)
	}

	var decoded []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}

	if len(decoded) != 1 {
		t.Fatalf("expected 1 item, got %d", len(decoded))
	}

	want := map[string]any{
		"title":        "Alpha",
		"summary":      "About alpha",
		"url":          "https://example.com/alpha",
		"published_at": "2026-03-04T09:30:00Z",
		"source":       "example",
	}
	for key, value := range want {
		if decoded[0][key] != value {
			t.Errorf("field %q: expected %v, got %v", key, value, decoded[0][key])
		}
	}
}

func TestJSONOutputOmitsUnknownDate(t *testing.T) {
	items := []processor.ProcessedItem{{Title: "Undated", Source: "example"}}

	var buf bytes.Buffer
	if err := NewJSONOutput(&buf).Output(items); err != nil {
		t.Fatalf("Output failed: %v", err)
	}

	var decoded []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if _, present := decoded[0]["published_at"]; present {
		t.Errorf("expected published_at to be omitted, got %v", decoded[0]["published_at"])
	}
}

func TestJSONOutputWritesEmptyArrayForNoItems(t *testing.T) {
	var buf bytes.Buffer
	if err := NewJSONOutput(&buf).Output(nil); err != nil {
		t.Fatalf("Output failed: %v", err)
	}

	var decoded []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("expected valid JSON for empty output, got %q", buf.String())
	}
	if len(decoded) != 0 {
		t.Fatalf("expected empty array, got %d items", len(decoded))
	}
}
