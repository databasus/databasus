package readerprotocol

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLine(t *testing.T) {
	t.Parallel()

	t.Run("keeps a path with spaces quotes and shell characters intact", func(t *testing.T) {
		t.Parallel()
		sentRequest := Request{Operation: OperationCopy, Path: "/srv/my app/'data'; $(touch x).db"}

		encodedLine, err := EncodeRequestLine(sentRequest)
		require.NoError(t, err)

		decodedRequest, err := DecodeRequestLine(encodedLine)

		require.NoError(t, err)
		assert.Equal(t, sentRequest, decodedRequest)
		assert.Equal(t, byte('\n'), encodedLine[len(encodedLine)-1])
	})

	t.Run("refuses a request with an unknown operation", func(t *testing.T) {
		t.Parallel()

		_, err := DecodeRequestLine([]byte(`{"operation":"delete","path":"/srv/app.db"}`))

		require.ErrorIs(t, err, ErrMalformedRequest)
	})

	t.Run("refuses a request without a path", func(t *testing.T) {
		t.Parallel()

		_, err := DecodeRequestLine([]byte(`{"operation":"check","path":""}`))

		require.ErrorIs(t, err, ErrMalformedRequest)
	})
}
