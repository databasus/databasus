//go:build !windows

package clienttools

func OpenClientDirectory(directory string) (string, func() error, error) {
	return directory, func() error { return nil }, nil
}
