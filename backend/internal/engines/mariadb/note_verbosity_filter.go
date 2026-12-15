package mariadb

import (
	"errors"
	"io"
	"regexp"
	"slices"
)

const (
	noteWindow = 16 << 10
	noteGuard  = `[ \t]*/\*M![0-9]{6}[ \t]+(?i:SET)[ \t]+`
	noteEnd    = `[ \t]*\*/[ \t]*;[ \t]*`
)

// MariaDB 11.1.2 satisfies the dump's numeric 100616 guard but lacks NOTE_VERBOSITY.
// Only the session setup and cleanup qualify. The same SQL can occur in stored programs.
var noteHeader = regexp.MustCompile(
	`\A(?:(?:--(?:[ \t][^\n]*)?|/\*M!999999\\- enable the sandbox mode \*/ *|` +
		`/\*![0-9]{5} SET (?:@OLD_[A-Z_]+=@@[A-Z_]+(?:, [A-Z_]+=0)?|NAMES [a-zA-Z0-9_]+|TIME_ZONE='[+-][0-9]{2}:[0-9]{2}') \*/;)?\r?\n)*` +
		`/\*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='[A-Z0-9_,]*' \*/;\r?\n(` +
		noteGuard + `(?i:@OLD_NOTE_VERBOSITY[ \t]*=[ \t]*@@NOTE_VERBOSITY[ \t]*,[ \t]*NOTE_VERBOSITY[ \t]*=[ \t]*0)` + noteEnd + `)(?:\r?\n|\z)`,
)

var noteFooter = regexp.MustCompile(
	`(?:\A|\n)/\*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION \*/;\r?\n(` +
		noteGuard + `(?i:NOTE_VERBOSITY[ \t]*=[ \t]*@OLD_NOTE_VERBOSITY)` + noteEnd +
		`)(?:\r?\n[ \t\r\n]*(?:-- Dump completed(?: on [0-9: -]+)?[ \t\r\n]*)?)?\z`,
)

type noteVerbosityFilter struct {
	source           io.Reader
	buffer           [3 * noteWindow]byte
	pending          []byte
	ready            int
	hasCheckedHeader bool
	err              error
}

func (f *noteVerbosityFilter) Read(dst []byte) (int, error) {
	if len(dst) == 0 {
		return 0, nil
	}

	if f.ready == 0 && f.err == nil {
		f.fill()
	}

	if f.ready == 0 {
		return 0, f.err
	}

	n := copy(dst, f.pending[:f.ready])
	f.pending = f.pending[n:]
	f.ready -= n

	return n, nil
}

func (f *noteVerbosityFilter) fill() {
	size := copy(f.buffer[:], f.pending)
	for size < len(f.buffer) && f.err == nil {
		var n int
		n, f.err = f.source.Read(f.buffer[size:])
		size += n
	}
	f.pending = f.buffer[:size]

	if !f.hasCheckedHeader {
		f.hasCheckedHeader = true
		// Only a clean end of input can terminate a directive without a line break.
		header := f.pending[:min(size, noteWindow)]
		match := noteHeader.FindSubmatchIndex(header)
		if match != nil && (header[match[1]-1] == '\n' || (size <= noteWindow && errors.Is(f.err, io.EOF))) {
			f.pending = slices.Delete(f.pending, match[2], match[3])
		}
	}

	// Keep the preceding byte to distinguish a complete footer line at the limit from a suffix.
	if f.err == nil {
		f.ready = len(f.pending) - noteWindow - 1
		return
	}

	if errors.Is(f.err, io.EOF) {
		start := max(0, len(f.pending)-noteWindow-1)
		match := noteFooter.FindSubmatchIndex(f.pending[start:])
		if match != nil && (len(f.pending) <= noteWindow || f.pending[start+match[0]] == '\n') {
			f.pending = slices.Delete(f.pending, start+match[2], start+match[3])
		}
	}

	f.ready = len(f.pending)
}
