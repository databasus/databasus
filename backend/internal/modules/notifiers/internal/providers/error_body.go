package providers

import "io"

// MaxErrorBodyBytes is how much of a failed response a send reads and shows to the user.
// NewHTTPClient explains why the response is shown at all. The limit protects the backend's memory.
// The user chooses the destination, so a server they control could send an endless response until
// the send timeout ends. Reading all of it would fill the memory and could crash the backend.
const MaxErrorBodyBytes = 8 * 1024

func ReadErrorBody(body io.Reader) []byte {
	errorBody, _ := io.ReadAll(io.LimitReader(body, MaxErrorBodyBytes))

	return errorBody
}
