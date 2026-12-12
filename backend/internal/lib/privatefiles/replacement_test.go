package privatefiles

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

const newContents = "complete replacement"

type interruptedSource struct{ hasWritten bool }

func (s *interruptedSource) Read(buffer []byte) (int, error) {
	if s.hasWritten {
		stopWriter()
	}
	s.hasWritten = true
	return copy(buffer, "partial"), nil
}

func TestPrivateFileReplacement(t *testing.T) {
	t.Parallel()
	if index := slices.Index(os.Args, "--private-writer"); index >= 0 {
		boundary := os.Args[index+1]
		spec := Replacement{
			Directory:   os.Args[index+2],
			Destination: os.Args[index+3],
			Source:      bytes.NewBufferString(newContents),
		}
		if boundary == "during" {
			spec.Source = new(interruptedSource)
		}
		temporary, err := prepare(spec)
		require.NoError(t, err)
		if boundary == "after" {
			require.NoError(t, replaceFile(temporary, spec))
		}
		stopWriter()
	}

	for _, name := range []string{"journal.json", "master.key", "secret.key"} {
		t.Run("preserves complete files when interrupted writing "+name, func(t *testing.T) {
			t.Parallel()
			for _, hasDestination := range []bool{false, true} {
				for _, boundary := range []string{"during", "before", "after"} {
					directory := t.TempDir()
					operation := filepath.Join(directory, "operation")
					require.NoError(t, EnsureDirectory(operation))
					destination := filepath.Join(operation, name)
					if name == "secret.key" {
						destination = filepath.Join(directory, name)
					}
					if hasDestination {
						require.NoError(t, os.WriteFile(destination, []byte("original"), 0o600))
					}

					child := exec.CommandContext(
						t.Context(),
						os.Args[0],
						"-test.run=^TestPrivateFileReplacement$",
						"--",
						"--private-writer",
						boundary,
						operation,
						destination,
					)
					output, err := child.CombinedOutput()
					var exit *exec.ExitError
					require.ErrorAs(t, err, &exit)
					require.Equal(t, "at boundary", string(output))

					switch {
					case boundary == "after":
						requireContents(t, destination, newContents)
					case hasDestination:
						requireContents(t, destination, "original")
					default:
						require.NoFileExists(t, destination)
					}

					if boundary == "during" {
						requireFreshCopy(
							t,
							Replacement{
								Directory:   operation,
								Destination: destination,
								Source:      bytes.NewBufferString(newContents),
							},
						)
					}
				}
			}
		})
	}

	for _, name := range []string{"journal.json", "master.key", "secret.key"} {
		t.Run("preserves the original when the filesystem refuses to replace "+name, func(t *testing.T) {
			t.Parallel()
			parent := t.TempDir()
			operation := filepath.Join(parent, "operation")
			require.NoError(t, EnsureDirectory(operation))
			destination := filepath.Join(operation, name)
			if name == "secret.key" {
				destination = filepath.Join(parent, name)
			}
			require.NoError(t, os.WriteFile(destination, []byte("original"), 0o600))
			before, err := os.Stat(destination)
			require.NoError(t, err)
			spec := Replacement{
				Directory:   operation,
				Destination: destination,
				Source:      bytes.NewBufferString(newContents),
			}
			temporary, err := prepare(spec)
			require.NoError(t, err)
			requireContents(t, temporary, newContents)

			blockRename(t, destination)
			require.Error(t, install(temporary, spec, replaceFile))

			after, err := os.Stat(destination)
			require.NoError(t, err)
			require.True(t, os.SameFile(before, after))
			requireContents(t, destination, "original")
		})
	}
}

func requireContents(t *testing.T, path, contents string) {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, contents, string(content))
}

func stopWriter() {
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		panic(err)
	}
	_, _ = os.Stdout.WriteString("at boundary")
	if err := process.Kill(); err != nil {
		panic(err)
	}
}

func requireFreshCopy(t *testing.T, spec Replacement) {
	t.Helper()
	copies, err := filepath.Glob(filepath.Join(spec.Directory, ".pending-*"))
	require.NoError(t, err)
	require.Len(t, copies, 1)
	abandoned := copies[0]
	requireContents(t, abandoned, "partial")
	fresh, err := prepare(spec)
	require.NoError(t, err)
	require.NotEqual(t, abandoned, fresh)
	require.Equal(t, spec.Directory, filepath.Dir(fresh))
	requireContents(t, fresh, newContents)
	require.NoError(t, verifyFile(fresh))
	require.NoError(t, install(fresh, spec, replaceFile))
	requireContents(t, spec.Destination, newContents)
	requireContents(t, abandoned, "partial")
}
