package game

import (
	"encoding/json"
	"fmt"
	"log"
	"million_board/services"
	"million_board/types"
	"sync"
	"sync/atomic"
	"time"

	"github.com/klauspost/compress/zstd"
)

// a snapshot is taken after this many changes, or this long after the last one
const _SNAPSHOT_CHANGES_ = 1_000
const _SNAPSHOT_INTERVAL_ = 5 * time.Minute
const _SNAPSHOT_RETRY_ = 30 * time.Second

var unsavedChanges atomic.Int64
var lastSnapshotAt = time.Now() // only touched by the resolver routine
var snapshotRunning sync.Mutex

func snapshotIfNeeded() {
	unsaved := unsavedChanges.Load()
	elapsed := time.Since(lastSnapshotAt)
	if unsaved == 0 || elapsed < _SNAPSHOT_RETRY_ {
		return
	}
	if unsaved >= _SNAPSHOT_CHANGES_ || elapsed >= _SNAPSHOT_INTERVAL_ {
		startSnapshot()
	}
}

// startSnapshot copies the state right away, and stores it without holding up the resolver.
func startSnapshot() {
	if !snapshotRunning.TryLock() {
		return // the changes stay unsaved, the next tick tries again
	}
	lastSnapshotAt = time.Now()
	store := captureSnapshot()
	go func() {
		defer snapshotRunning.Unlock()
		store()
	}()
}

// PerformSnapshot stores the final state, StopProcessing must be called first.
func PerformSnapshot() error {
	snapshotRunning.Lock() // wait for the one in progress
	defer snapshotRunning.Unlock()
	return captureSnapshot()()
}

// captureSnapshot must run on the resolver routine, or after it stopped. Players can keep
// playing meanwhile: each board is read atomically, and the levels above only change on
// this routine. Boards that finish during the copy are resolved by DecodeSnapshot.
func captureSnapshot() (store func() error) {
	changes := unsavedChanges.Swap(0)
	levels := captureLevels()
	ties := append([]types.TiedInstruction{}, tiedBuffer...)
	services.UpdateSnapshot(levels[0])

	return func() error {
		err := services.Mongo.StoreGridSnapshot(levels, ties)
		if err != nil {
			unsavedChanges.Add(changes)
			log.Printf("error storing snapshot: %v, please check the logs", err)
			return err
		}
		log.Printf("successfully took a snapshot of game state!")
		return nil
	}
}

// publishSnapshot updates the board shown before login, without storing it
func publishSnapshot() {
	services.UpdateSnapshot(captureLevels()[0])
}

// Level 1 contains values up to 4 (STARTED_BLUE) so it uses 1 byte per cell,
// the other levels are bit-packed.
func captureLevels() (levels [6][]byte) {
	levels[1] = make([]byte, len(boards))
	level0 := make([]uint32, _GRID_SIZE_*_GRID_SIZE_)
	for i := range boards {
		b := atomic.LoadUint32(&boards[i])
		levels[1][i] = byte(boardToLevel1(b))
		x, y := i%_BOARD_SIZE_*3, i/_BOARD_SIZE_*3
		for cell := range 9 {
			level0[idx_raw(x+cell%3, y+cell/3, _GRID_SIZE_)] = boardCell(b, cell)
		}
	}
	levels[0] = bitPackFullGrid(level0)
	for lod := 2; lod < 6; lod++ {
		levels[lod] = bitPackFullGrid(grids[lod])
	}
	return levels
}

// DecodeSnapshot restores the game state, it must be called before StartProcessing.
func DecodeSnapshot(snapshot types.GameStateSnapshot) error {
	decoder, err := zstd.NewReader(nil)
	if err != nil {
		return err
	}
	defer decoder.Close()

	packedLevels := [6][]byte{
		snapshot.Level_0_Packed_Zstd,
		snapshot.Level_1_Packed_Zstd,
		snapshot.Level_2_Packed_Zstd,
		snapshot.Level_3_Packed_Zstd,
		snapshot.Level_4_Packed_Zstd,
		snapshot.Level_5_Packed_Zstd,
	}

	// decode everything before changing the state
	var levels [6][]byte
	for lod, packed := range packedLevels {
		size := sizeAtLod(lod)
		expected := (size*size + 3) / 4
		if lod == 1 {
			expected = size * size
		}
		if levels[lod], err = decoder.DecodeAll(packed, nil); err != nil {
			return fmt.Errorf("level %d: %w", lod, err)
		}
		if len(levels[lod]) != expected {
			return fmt.Errorf("level %d: expected %d bytes, got %d", lod, expected, len(levels[lod]))
		}
	}
	var ties []types.TiedInstruction
	if snapshot.TiedCells_Packed_Zstd != nil {
		decoded, err := decoder.DecodeAll(snapshot.TiedCells_Packed_Zstd, nil)
		if err != nil {
			return fmt.Errorf("tied cells: %w", err)
		}
		if err := json.Unmarshal(decoded, &ties); err != nil {
			return fmt.Errorf("tied cells: %w", err)
		}
	}

	level0 := bitUnpackFullGrid(levels[0], _GRID_SIZE_*_GRID_SIZE_)
	for i := range boards {
		x, y := i%_BOARD_SIZE_*3, i/_BOARD_SIZE_*3
		var cells board
		for cell := range 9 {
			cells |= level0[idx_raw(x+cell%3, y+cell/3, _GRID_SIZE_)] << (cell * 2)
		}
		boards[i] = boardFromLevels(cells, uint32(levels[1][i]))
	}
	for lod := 2; lod < 6; lod++ {
		grids[lod] = bitUnpackFullGrid(levels[lod], len(grids[lod]))
	}
	tiedBuffer = ties

	resolvePending()
	return nil
}

func bitPackFullGrid(grid []uint32) []byte {
	packed := make([]byte, (len(grid)+3)/4)
	for i, val := range grid {
		packed[i/4] |= byte((val & 0x03) << ((i % 4) * 2))
	}
	return packed
}

func bitUnpackFullGrid(packed []byte, size int) []uint32 {
	grid := make([]uint32, size)
	for i := range grid {
		grid[i] = uint32((packed[i/4] >> ((i % 4) * 2)) & 0x03)
	}
	return grid
}
