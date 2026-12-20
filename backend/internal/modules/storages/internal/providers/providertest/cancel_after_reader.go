package providertest

import (
	"bytes"
	"io"
)

type cancellation func()

func (cancel cancellation) Read([]byte) (int, error) {
	cancel()
	return 0, io.EOF
}

func NewCancelAfterReader(content []byte, offset int, cancel func()) io.Reader {
	return io.MultiReader(bytes.NewReader(content[:offset]), cancellation(cancel), bytes.NewReader(content[offset:]))
}
