// Package readerprotocol is what the SQLite reader on the user's server and Databasus share: the
// request the reader takes from stdin, the line it prints once it may receive one, and the failure
// line it prints to stderr. It imports no SQLite, so the server can use it without the driver.
package readerprotocol

import (
	"encoding/json"
	"fmt"
)

// ReadyLine is the first line the reader prints. Databasus sends the request only after reading
// it: busybox head reads its input through a stdio buffer, so a request sent right behind the
// reader's own bytes could vanish into the head that delivered the reader.
const ReadyLine = "databasus-sqlite-reader ready"

type Operation string

const (
	// OperationCheck opens the database the way a copy would and reads nothing but its header.
	OperationCheck Operation = "check"
	// OperationCopy writes the pages of the database to stdout as one zstd frame.
	OperationCopy Operation = "copy"
)

// Request is one JSON line on stdin. The path travels here and never on a command line, so no
// character in it reaches a shell.
type Request struct {
	Operation Operation `json:"operation"`
	Path      string    `json:"path"`
}

// EncodeRequestLine ends the line with the newline the reader waits for.
func EncodeRequestLine(request Request) ([]byte, error) {
	encodedRequest, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode the SQLite reader request: %w", err)
	}

	return append(encodedRequest, '\n'), nil
}

func DecodeRequestLine(line []byte) (Request, error) {
	var request Request

	if err := json.Unmarshal(line, &request); err != nil {
		return Request{}, fmt.Errorf("%w: %w", ErrMalformedRequest, err)
	}

	switch request.Operation {
	case OperationCheck, OperationCopy:
	default:
		return Request{}, fmt.Errorf("%w: unknown operation %q", ErrMalformedRequest, request.Operation)
	}

	if request.Path == "" {
		return Request{}, fmt.Errorf("%w: the path is empty", ErrMalformedRequest)
	}

	return request, nil
}
