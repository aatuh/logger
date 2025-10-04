package format

import (
	"fmt"
	"strings"
	"time"

	"github.com/aatuh/logger/v2/core"
)

// ConsoleFormatter formats messages for human-readable console output
type ConsoleFormatter struct{}

// Format formats a log message for console output.
//
// Parameters:
//   - msg: The log message to format.
//
// Returns:
//   - []byte: The formatted console bytes.
//   - error: Any error that occurred during formatting.
func (f *ConsoleFormatter) Format(msg core.LogMessage) ([]byte, error) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s [%s]", time.Now().Format("15:04:05.000"), msg.Severity))
	if msg.Message != nil {
		sb.WriteString(fmt.Sprintf(" %v", msg.Message))
	}
	if msg.Data != nil {
		sb.WriteString(fmt.Sprintf(" data=%v", msg.Data))
	}
	if msg.Extra != nil {
		sb.WriteString(fmt.Sprintf(" extra=%v", msg.Extra))
	}
	return []byte(sb.String()), nil
}
