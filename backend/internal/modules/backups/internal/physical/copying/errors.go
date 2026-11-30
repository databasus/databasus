package copying

import "errors"

var (
	// ErrSourceRead marks an attempt that could not open or read the stored copy it copies from. It
	// says nothing about the target storage, so it never counts against it.
	ErrSourceRead  = errors.New("read the source of the physical backup copy")
	ErrTargetWrite = errors.New("write the physical backup copy into its storage")
)
