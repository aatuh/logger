package security

import (
	"strings"

	"github.com/aatuh/logger/v2/core"
)

// SecretScrubber scrubs sensitive data from log messages
type SecretScrubber struct {
	// Placeholder implementation
}

func NewSecretScrubber() *SecretScrubber {
	return &SecretScrubber{}
}

// ScrubLogMessage scrubs sensitive data from a log message.
//
// Parameters:
//   - msg: The log message to scrub.
//
// Returns:
//   - core.LogMessage: The scrubbed log message.
func (s *SecretScrubber) ScrubLogMessage(msg core.LogMessage) core.LogMessage {
	// Create a copy to avoid modifying the original
	scrubbed := msg

	// Scrub data if it's a map
	if dataMap, ok := msg.Data.(map[string]any); ok {
		scrubbedData := make(map[string]any)
		for k, v := range dataMap {
			scrubbedData[k] = s.scrubValue(k, v)
		}
		scrubbed.Data = scrubbedData
	}

	// Scrub extra if it's a map
	if extraMap, ok := msg.Extra.(map[string]any); ok {
		scrubbedExtra := make(map[string]any)
		for k, v := range extraMap {
			scrubbedExtra[k] = s.scrubValue(k, v)
		}
		scrubbed.Extra = scrubbedExtra
	}

	return scrubbed
}

// scrubValue scrubs a single value based on the key name
func (s *SecretScrubber) scrubValue(key string, value any) any {
	keyLower := strings.ToLower(key)

	// Check for common sensitive field names
	if strings.Contains(keyLower, "password") ||
		strings.Contains(keyLower, "token") ||
		strings.Contains(keyLower, "secret") ||
		strings.Contains(keyLower, "key") ||
		strings.Contains(keyLower, "auth") {
		return "[REDACTED]"
	}

	return value
}
