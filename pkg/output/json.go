// ABOUTME: Machine-readable output for piping summaries into other tools
// ABOUTME: Writes items as a JSON array with RFC 3339 publication dates

package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/jfeddern/tech-summary/pkg/processor"
)

type JSONOutput struct {
	writer io.Writer
}

func NewJSONOutput(writer io.Writer) *JSONOutput {
	return &JSONOutput{writer: writer}
}

func (j *JSONOutput) Output(items []processor.ProcessedItem) error {
	// An empty run still produces a valid array, so consumers can parse
	// unconditionally.
	if items == nil {
		items = []processor.ProcessedItem{}
	}

	encoder := json.NewEncoder(j.writer)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(items); err != nil {
		return fmt.Errorf("failed to encode items as JSON: %w", err)
	}

	return nil
}
