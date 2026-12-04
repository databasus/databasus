package readerprotocol

import "errors"

var ErrMalformedRequest = errors.New("malformed SQLite reader request")

// ClassifiedError is a failure the reader reports with the step that failed. Message is what the user
// reads, such as "cannot read /srv/app.db: permission denied".
type ClassifiedError struct {
	Class   FailureClass
	Message string
}

func (e *ClassifiedError) Error() string {
	return e.Message
}
