package format

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aatuh/logger/v2/core"
)

// LogfmtFormatter formats messages in logfmt style
type LogfmtFormatter struct{}

// Format formats a log message as logfmt.
//
// Parameters:
//   - msg: The log message to format.
//
// Returns:
//   - []byte: The formatted logfmt bytes.
//   - error: Any error that occurred during formatting.
func (f *LogfmtFormatter) Format(msg core.LogMessage) ([]byte, error) {
	var parts []string
	parts = append(parts, "time="+time.Now().UTC().Format(time.RFC3339))
	parts = append(parts, "level="+safeKey(string(msg.Severity)))

	if msg.Message != nil {
		parts = append(parts, "msg="+safeVal(fmt.Sprint(msg.Message)))
	}
	if m, ok := msg.Data.(map[string]any); ok {
		for k, v := range m {
			parts = append(parts, safeKey(k)+"="+safeVal(fmt.Sprint(v)))
		}
	} else if msg.Data != nil {
		parts = append(parts, "data="+safeVal(fmt.Sprint(msg.Data)))
	}
	if m, ok := msg.Extra.(map[string]any); ok {
		for k, v := range m {
			parts = append(parts, safeKey(k)+"="+safeVal(fmt.Sprint(v)))
		}
	} else if msg.Extra != nil {
		parts = append(parts, "extra="+safeVal(fmt.Sprint(msg.Extra)))
	}
	return []byte(strings.Join(parts, " ")), nil
}

func safeKey(s string) string {
	s = strings.TrimSpace(s)
	// keys: allow [A-Za-z0-9_.-], replace others with '_'
	b := make([]rune, 0, len(s))
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b = append(b, r)
		} else {
			b = append(b, '_')
		}
	}
	if len(b) == 0 {
		return "key"
	}
	return string(b)
}

func needsQuotes(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		switch r {
		case ' ', '=', '"':
			return true
		}
	}
	return false
}

func safeVal(s string) string {
	if needsQuotes(s) {
		return strconv.Quote(s)
	}
	return s
}
