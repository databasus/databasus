package restore

import "strings"

// Running out of space can interrupt a valid restore before the disk watcher fires.
func IsDiskExhausted(stderrTail string) bool {
	lowered := strings.ToLower(stderrTail)

	for _, sig := range []string{
		"no space left on device",
		"could not extend",
		"disk full",
		"wrote only",
	} {
		if strings.Contains(lowered, sig) {
			return true
		}
	}

	return false
}
