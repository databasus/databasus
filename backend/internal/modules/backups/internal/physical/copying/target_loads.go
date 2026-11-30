package copying

import (
	"sync"

	"github.com/google/uuid"
)

const (
	// One large copy per target storage keeps a sync of many old backups from flooding one NAS or SFTP
	// server. WAL copies spend most of their time on provider latency, so three of them run beside it.
	maxLargeCopiesPerStorage = 1
	maxSmallCopiesPerStorage = 3
	maxLargeCopiesPerProcess = 4
	maxSmallCopiesPerProcess = 12
	// A storage whose last finished write failed gets one probing attempt at a time, so a dead storage
	// costs one attempt per retry instead of every slot.
	maxCopiesPerFailingStorage = 1
)

// targetLoads counts the running copies of every target storage and of the process, and remembers
// which storages refused their last write. A single instance runs the worker, so memory is enough;
// after a restart every storage starts as healthy.
type targetLoads struct {
	mutex        sync.Mutex
	runningLarge int
	runningSmall int
	byStorage    map[uuid.UUID]*targetLoad
}

type targetLoad struct {
	runningLarge int
	runningSmall int
	isFailing    bool
}

// freeSlots is how many more copies of one slot kind a pass may claim: per storage the worker knows,
// a default for every other storage, and for the whole process.
type freeSlots struct {
	StorageIDs        []uuid.UUID
	StorageSlots      []int
	DefaultPerStorage int
	Process           int
}

func newTargetLoads() *targetLoads {
	return &targetLoads{
		mutex:        sync.Mutex{},
		runningLarge: 0,
		runningSmall: 0,
		byStorage:    map[uuid.UUID]*targetLoad{},
	}
}

func (l *targetLoads) getFreeSlots(slot slotKind) freeSlots {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	free := freeSlots{
		StorageIDs:        make([]uuid.UUID, 0, len(l.byStorage)),
		StorageSlots:      make([]int, 0, len(l.byStorage)),
		DefaultPerStorage: maxSmallCopiesPerStorage,
		Process:           maxSmallCopiesPerProcess - l.runningSmall,
	}
	if slot == slotLarge {
		free.DefaultPerStorage = maxLargeCopiesPerStorage
		free.Process = maxLargeCopiesPerProcess - l.runningLarge
	}

	for storageID, load := range l.byStorage {
		free.StorageIDs = append(free.StorageIDs, storageID)
		free.StorageSlots = append(free.StorageSlots, load.getFreeSlots(slot))
	}

	return free
}

func (l *targetLoads) start(storageID uuid.UUID, slot slotKind) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	load := l.getOrAdd(storageID)
	if slot == slotLarge {
		load.runningLarge++
		l.runningLarge++

		return
	}

	load.runningSmall++
	l.runningSmall++
}

func (l *targetLoads) finish(storageID uuid.UUID, slot slotKind) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	load := l.getOrAdd(storageID)
	if slot == slotLarge {
		load.runningLarge--
		l.runningLarge--
	} else {
		load.runningSmall--
		l.runningSmall--
	}

	l.forgetIdle(storageID, load)
}

func (l *targetLoads) setFailing(storageID uuid.UUID, isFailing bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	load := l.getOrAdd(storageID)
	load.isFailing = isFailing
	l.forgetIdle(storageID, load)
}

func (l *targetLoads) getOrAdd(storageID uuid.UUID) *targetLoad {
	load, isKnown := l.byStorage[storageID]
	if !isKnown {
		load = &targetLoad{runningLarge: 0, runningSmall: 0, isFailing: false}
		l.byStorage[storageID] = load
	}

	return load
}

// forgetIdle drops a healthy storage with nothing running, so the map holds only the storages that
// limit the next claim.
func (l *targetLoads) forgetIdle(storageID uuid.UUID, load *targetLoad) {
	if load.runningLarge == 0 && load.runningSmall == 0 && !load.isFailing {
		delete(l.byStorage, storageID)
	}
}

func (load *targetLoad) getFreeSlots(slot slotKind) int {
	if load.isFailing {
		return max(maxCopiesPerFailingStorage-load.runningLarge-load.runningSmall, 0)
	}

	if slot == slotLarge {
		return max(maxLargeCopiesPerStorage-load.runningLarge, 0)
	}

	return max(maxSmallCopiesPerStorage-load.runningSmall, 0)
}
