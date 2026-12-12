package privatefiles

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type Replacement struct {
	Directory   string
	Destination string
	Source      io.Reader
}

func Write(path string, content []byte) error {
	return Replace(Replacement{Directory: filepath.Dir(path), Destination: path, Source: bytes.NewReader(content)})
}

func Replace(spec Replacement) error {
	temporary, err := prepare(spec)
	if err != nil {
		return err
	}

	return install(temporary, spec, replaceFile)
}

func prepare(spec Replacement) (string, error) {
	path := filepath.Join(spec.Directory, ".pending-"+rand.Text())
	file, err := Create(path)
	if err != nil {
		return "", err
	}

	_, writeErr := io.Copy(file, spec.Source)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		_ = os.Remove(path)
		return "", err
	}

	return path, nil
}

func install(temporary string, spec Replacement, rename func(string, Replacement) error) error {
	if err := rename(temporary, spec); err != nil {
		_ = os.Remove(temporary)
		return err
	}

	return verifyFile(spec.Destination)
}
