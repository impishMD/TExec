package task_logger

import "strings"

// DebugPrefix is internal to the ordered executor -> server log stream.
// Escape literal command output before it can enter that stream.
const DebugPrefix = "\x1etexec_notify:"

func CommandLine(line string) string {
	if strings.HasPrefix(line, DebugPrefix) {
		return strings.TrimPrefix(line, "\x1e")
	}
	return line
}
