package backuping

import "time"

const (
	bastionOpenTimeout            = 30 * time.Second
	clusterSizeProbeTimeout       = 30 * time.Second
	maxConsecutiveFailedIncrTries = 3
	recentFullAttemptsWindow      = 3
	requestSchedulerInterval      = time.Second
	schedulerInterval             = 15 * time.Second
)

const (
	streamFirstByteTimeout   = 10 * time.Minute
	streamSourceStallTimeout = 60 * time.Second
	// streamOutputStallTimeout outlasts a storage incident of a few minutes, and bounds the WAL the
	// backup's replication slot keeps on the source behind a storage that stopped accepting data.
	streamOutputStallTimeout = 10 * time.Minute
	streamStallPollInterval  = 10 * time.Second
	streamProgressInterval   = 5 * time.Second
)
