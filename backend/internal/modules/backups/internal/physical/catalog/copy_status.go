package catalog

// CopyStatus is the state of one copy of a physical backup artifact in one storage. A running
// attempt is COPYING.
type CopyStatus string

const (
	CopyStatusPending CopyStatus = "PENDING"
	CopyStatusCopying CopyStatus = "COPYING"
	CopyStatusStored  CopyStatus = "STORED"
)

// ReportedCopyStatus is the state of a copy the list shows. A copy that is not stored is FAILING once
// an attempt failed, through its retries, so its state does not flip on every attempt.
type ReportedCopyStatus string

const (
	ReportedCopyStatusPending ReportedCopyStatus = "PENDING"
	ReportedCopyStatusStored  ReportedCopyStatus = "STORED"
	ReportedCopyStatusFailing ReportedCopyStatus = "FAILING"
)
