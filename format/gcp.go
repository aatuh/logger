package format

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/aatuh/logger/v2/core"
)

// GCPFormatter formats messages for Google Cloud Logging
type GCPFormatter struct{}

// Format formats a log message for GCP Cloud Logging.
//
// Parameters:
//   - msg: The log message to format.
//
// Returns:
//   - []byte: The formatted GCP bytes.
//   - error: Any error that occurred during formatting.
//
// GCPFormatter formats messages for Google Cloud Logging.
func (f *GCPFormatter) Format(msg core.LogMessage) ([]byte, error) {
	gcp := make(map[string]any)
	gcp["severity"] = strings.ToUpper(string(msg.Severity))

	if msg.Message != nil {
		gcp["message"] = msg.Message
	}

	payload := make(map[string]any)

	if msg.Data != nil {
		if dataMap, ok := msg.Data.(map[string]any); ok {
			for k, v := range dataMap {
				payload[k] = v
			}
		} else {
			payload["data"] = msg.Data
		}
	}

	if msg.Extra != nil {
		if extra, ok := msg.Extra.(*core.ExtraData); ok && extra != nil {
			if extra.TraceID != "" {
				project := os.Getenv("GOOGLE_CLOUD_PROJECT")
				if project == "" {
					project = "placeholder-project"
				}
				gcp["logging.googleapis.com/trace"] =
					fmt.Sprintf("projects/%s/traces/%s", project, extra.TraceID)
			}
			if extra.UserID != "" {
				payload["user_id"] = extra.UserID
			}
			if extra.RequestID != "" {
				payload["request_id"] = extra.RequestID
			}
			if extra.SpanID != "" {
				payload["span_id"] = extra.SpanID
			}
		} else if extraMap, ok := msg.Extra.(map[string]any); ok {
			for k, v := range extraMap {
				payload[k] = v
			}
		} else {
			payload["extra"] = msg.Extra
		}
	}

	if len(payload) > 0 {
		gcp["jsonPayload"] = payload
	}

	return json.Marshal(gcp)
}
