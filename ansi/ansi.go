package ansi

import (
	"os"
)

// ANSICode represents a color and formatting code.
type ANSICode string

// ANSICodes for colored and formatted output.
var (
	ANSICodeCyan         = ANSICode("\033[36m")
	ANSICodeLightGreen   = ANSICode("\033[92m")
	ANSICodeOrange       = ANSICode("\033[33m")
	ANSICodeRed          = ANSICode("\033[31m")
	ANSICodeLightBlue    = ANSICode("\033[94m")
	ANSICodeGray         = ANSICode("\033[90m")
	ANSICodeBrightYellow = ANSICode("\033[93m")
	ANSICodeMagenta      = ANSICode("\033[35m")
	ANSICodeReset        = ANSICode("\033[0m")
)

// ShouldUseANSI returns true if we should emit ANSI codes.
//
// This function checks the NO_COLOR environment variable and performs
// a TTY heuristic to determine if ANSI codes should be used.
//
// Returns:
//   - bool: true if ANSI codes should be used, false otherwise.
func ShouldUseANSI() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	// If not a char device, assume redirected.
	return (fi.Mode() & os.ModeCharDevice) != 0
}
