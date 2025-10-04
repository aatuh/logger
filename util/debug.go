package util

import (
	"fmt"
	"os"
)

// DebugPrint prints a value for debugging purposes.
//
// Parameters:
//   - v: The value to print.
func DebugPrint(v any) {
	fmt.Fprintf(os.Stderr, "DEBUG: %v\n", v)
}
