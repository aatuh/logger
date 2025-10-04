package format

import (
	"encoding/json"

	"github.com/aatuh/logger/v2/core"
)

// JSONFormatter formats messages as JSON
type JSONFormatter struct {
	Compact bool
}

// Format formats a log message as JSON.
//
// Parameters:
//   - msg: The log message to format.
//
// Returns:
//   - []byte: The formatted JSON bytes.
//   - error: Any error that occurred during JSON marshaling.
func (f *JSONFormatter) Format(msg core.LogMessage) ([]byte, error) {
	if f.Compact {
		return json.Marshal(msg)
	}
	return json.MarshalIndent(msg, "", "  ")
}
