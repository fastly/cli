package argparser

import (
	"io"
	"os"
)

var jsonOutputMode bool

// SetJSONMode records whether the current command requested --json output.
// Informational messages must not be written to stdout in JSON mode.
func SetJSONMode(enabled bool) {
	jsonOutputMode = enabled
}

// ResetJSONMode clears JSON output mode. Call at the start of each command.
func ResetJSONMode() {
	jsonOutputMode = false
}

// DiagnosticOut returns the writer for informational CLI messages. In JSON mode
// these go to stderr so stdout remains machine-readable JSON.
func DiagnosticOut(stdout io.Writer) io.Writer {
	if jsonOutputMode {
		return os.Stderr
	}
	return stdout
}