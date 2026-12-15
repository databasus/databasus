package mariadb

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestNoteVerbosityFilter(t *testing.T) {
	t.Parallel()
	for _, sizeMB := range []int{1, 8} {
		t.Run(fmt.Sprintf("bounds read ahead with a %d MiB insert", sizeMB), func(t *testing.T) {
			t.Parallel()
			body := "\nINSERT INTO messages VALUES ('" + strings.Repeat("x", sizeMB<<20) + "');\n"
			dump := dumpPreamble + saveNotes + body + restoreCollation + resetNotes
			source := strings.NewReader(dump)
			filter := &noteVerbosityFilter{source: source}
			var output bytes.Buffer
			chunk := make([]byte, 1024)

			for {
				n, err := filter.Read(chunk)
				output.Write(chunk[:n])
				consumed := len(dump) - source.Len()
				skipped := 0

				if consumed >= len(dumpPreamble+saveNotes) {
					skipped += len(saveNotes)
				}

				if source.Len() == 0 {
					skipped += len(resetNotes)
				}

				ahead := consumed - output.Len() - skipped
				require.GreaterOrEqual(t, ahead, 0)
				require.LessOrEqual(t, ahead, 64<<10)

				if errors.Is(err, io.EOF) {
					break
				}
				require.NoError(t, err)
				require.Positive(t, n)
			}

			require.Equal(t, dumpPreamble+body+restoreCollation, output.String())
		})
	}

	const dump = dumpPreamble + saveNotes + "\n" + restoreCollation + resetNotes

	t.Run("delivers the tail once with fragmented reads and a final byte alongside EOF", func(t *testing.T) {
		t.Parallel()
		filter := &noteVerbosityFilter{source: iotest.DataErrReader(iotest.OneByteReader(strings.NewReader(dump)))}
		var output bytes.Buffer
		_, err := io.CopyBuffer(struct{ io.Writer }{&output}, filter, make([]byte, 1))
		require.NoError(t, err)

		require.Equal(t, dumpPreamble+"\n"+restoreCollation, output.String())
	})

	t.Run("preserves the tail when the stream fails before EOF", func(t *testing.T) {
		t.Parallel()
		source := io.MultiReader(strings.NewReader(dump), iotest.ErrReader(io.ErrUnexpectedEOF))
		output, err := io.ReadAll(&noteVerbosityFilter{source: iotest.DataErrReader(source)})
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)

		require.Equal(t, dumpPreamble+"\n"+restoreCollation+resetNotes, string(output))
	})
}

func TestNoteVerbosityBoundaries(t *testing.T) {
	t.Parallel()

	t.Run("recognizes a header at the boundary only when the line ends there", func(t *testing.T) {
		t.Parallel()
		header := padHeaderToWindow(saveNotes + "\n")
		require.Equal(t, header+"\n", restoreClientSQL(t, header+saveNotes+"\n"))
		oversized := "\n" + header + saveNotes + "\n"
		require.Equal(t, oversized, restoreClientSQL(t, oversized))

		header = padHeaderToWindow(saveNotes)
		require.Equal(t, header, restoreClientSQL(t, header+saveNotes))
		continued := header + saveNotes + " SELECT 1;"
		require.Equal(t, continued, restoreClientSQL(t, continued))
	})

	t.Run("recognizes a footer only when the collation line fits in full", func(t *testing.T) {
		t.Parallel()
		const trailer = "\n\n-- Dump completed on 2026-01-01 10:11:12\n"
		padding := strings.Repeat(" ", noteWindow-len(restoreCollation+resetNotes+trailer))
		footer := restoreCollation + resetNotes + trailer + padding
		dump := dumpPreamble + saveNotes + "\n" + footer

		require.Equal(t, dumpPreamble+"\n"+restoreCollation+trailer+padding, restoreClientSQL(t, dump))
		require.Equal(t, dumpPreamble+"\n"+footer+" ", restoreClientSQL(t, dump+" "))
	})
}

func padHeaderToWindow(directive string) string {
	padding := noteWindow - len("-- \n"+dumpPreamble+directive)
	return "-- " + strings.Repeat("x", padding) + "\n" + dumpPreamble
}
