package security

import (
	"fmt"

	"github.com/aatuh/logger/v2/core"
)

// SizeLimiter limits the size of log messages
type SizeLimiter struct {
	MaxBytes int
	MaxDepth int
}

func NewSizeLimiter(maxBytes, maxDepth int) *SizeLimiter {
	return &SizeLimiter{
		MaxBytes: maxBytes,
		MaxDepth: maxDepth,
	}
}

// LimitSize limits the size of a log message.
//
// Parameters:
//   - msg: The log message to limit.
//
// Returns:
//   - core.LogMessage: The size-limited log message.
func (s *SizeLimiter) LimitSize(msg core.LogMessage) core.LogMessage {
	// Create a copy to avoid modifying the original
	limited := msg

	// Limit data if it's a map
	if dataMap, ok := msg.Data.(map[string]any); ok {
		limitedData := make(map[string]any)
		for k, v := range dataMap {
			limitedData[k] = s.limitValue(v)
		}
		limited.Data = limitedData
	} else if msg.Data != nil {
		limited.Data = s.limitValue(msg.Data)
	}

	// Limit extra if it's a map
	if extraMap, ok := msg.Extra.(map[string]any); ok {
		limitedExtra := make(map[string]any)
		for k, v := range extraMap {
			limitedExtra[k] = s.limitValue(v)
		}
		limited.Extra = limitedExtra
	} else if msg.Extra != nil {
		limited.Extra = s.limitValue(msg.Extra)
	}

	return limited
}

// limitValue limits a single value based on size constraints
func (s *SizeLimiter) limitValue(value any) any {
	str := fmt.Sprintf("%v", value)
	if len(str) > s.MaxBytes {
		return str[:s.MaxBytes] + "...[TRUNCATED]"
	}
	return value
}
