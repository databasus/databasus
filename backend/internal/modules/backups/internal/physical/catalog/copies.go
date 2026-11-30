package catalog

// Copies holds the copy repository of each artifact kind, so the services that publish, read or
// delete artifacts take them as one dependency. A publication plans copies in the same transaction
// and wakes the copy worker through DeliveryWake after the commit. A deletion of copies cancels their
// running attempts through Attempts after the commit.
type Copies struct {
	Backups         *BackupCopyRepository
	WalSegments     *WalSegmentCopyRepository
	WalHistoryFiles *WalHistoryFileCopyRepository
	DeliveryWake    *CopyDeliveryWake
	Attempts        *CopyAttempts
}
