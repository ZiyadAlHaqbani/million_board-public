package services

import "sync/atomic"

var _SNAPSHOT_ atomic.Pointer[[]uint8]

// the snapshot must not be modified after this call
func UpdateSnapshot(snapshot []uint8) {
	_SNAPSHOT_.Store(&snapshot)
}

func GetSnapshot() []uint8 {
	if snapshot := _SNAPSHOT_.Load(); snapshot != nil {
		return *snapshot
	}
	return nil
}
