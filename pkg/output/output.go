// ABOUTME: Shared contract for the ways a summary can be presented
// ABOUTME: Implemented by the console and JSON formats

package output

import "github.com/jfeddern/tech-summary/pkg/processor"

// Writer presents processed items to the user.
type Writer interface {
	Output(items []processor.ProcessedItem) error
}
