package format

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aatuh/logger/v2/core"
)

// ECSFormatter formats messages as Elastic Common Schema JSON
type ECSFormatter struct{}

// Format formats a log message as ECS (Elastic Common Schema).
//
// Parameters:
//   - msg: The log message to format.
//
// Returns:
//   - []byte: The formatted ECS bytes.
//   - error: Any error that occurred during formatting.
func (f *ECSFormatter) Format(msg core.LogMessage) ([]byte, error) {
	ecs := make(map[string]any)
	ecs["@timestamp"] = time.Now().Format(time.RFC3339Nano)
	ecs["log.level"] = strings.ToLower(string(msg.Severity))
	if msg.Message != nil {
		ecs["message"] = msg.Message
	}
	if msg.Data != nil {
		ecs["ecs.data"] = msg.Data
	}
	if msg.Extra != nil {
		ecs["ecs.extra"] = msg.Extra
	}
	b, err := json.Marshal(ecs)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal ECS JSON: %w", err)
	}
	return b, nil
}
