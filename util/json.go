package util

import (
	"encoding/json"
	"fmt"
)

// AnyToJSONString converts any value to a JSON string.
//
// Parameters:
//   - v: The value to convert to JSON.
//
// Returns:
//   - string: The JSON string representation.
//   - error: Any error that occurred during JSON marshaling.
func AnyToJSONString(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return string(b), nil
}

// MustAnyToJSONString converts any value to a JSON string, panicking on error.
//
// Parameters:
//   - v: The value to convert to JSON.
//
// Returns:
//   - string: The JSON string representation.
func MustAnyToJSONString(v any) string {
	s, err := AnyToJSONString(v)
	if err != nil {
		panic(err)
	}
	return s
}
