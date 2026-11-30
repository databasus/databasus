package storagewriteincidents

// WriteKind is what a database failed to write into a storage. The notification names the kinds
// that failed since the incident's first failure.
type WriteKind string

const (
	WriteKindBackupCopy      WriteKind = "BACKUP_COPY"
	WriteKindWalSegment      WriteKind = "WAL_SEGMENT"
	WriteKindTimelineHistory WriteKind = "TIMELINE_HISTORY"
)

func (k WriteKind) getDescription() string {
	switch k {
	case WriteKindBackupCopy:
		return "backup copies"
	case WriteKindWalSegment:
		return "WAL"
	case WriteKindTimelineHistory:
		return "timeline history"
	default:
		return string(k)
	}
}
