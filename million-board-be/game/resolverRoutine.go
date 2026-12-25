package game

import (
	"log"
	"million_board/types"
	"sync/atomic"
	"time"
)

const _TIE_EXPIRATION_MS_ int64 = 5 * 60 * 1000 // 5 minutes in milliseconds

var resolverChannel = make(chan types.ResolveInstruction, 1024)
var stopResolver = make(chan struct{})
var resolverDone = make(chan struct{})

// only touched by the resolver routine once it has started
var tiedBuffer []types.TiedInstruction

// StartProcessing must be called once, after the game state is loaded.
func StartProcessing() {
	publishSnapshot()
	go resolverRoutine()
}

// StopProcessing returns once everything that was queued is resolved.
func StopProcessing() {
	close(stopResolver)
	<-resolverDone
}

func resolverRoutine() {
	defer close(resolverDone)

	tieTicker := time.NewTicker(2 * time.Minute)
	defer tieTicker.Stop()
	snapshotTicker := time.NewTicker(5 * time.Second)
	defer snapshotTicker.Stop()

	for {
		select {
		case instruction := <-resolverChannel:
			resolveInstruction(instruction)
		case <-tieTicker.C:
			processExpiredTies()
		case <-snapshotTicker.C:
			snapshotIfNeeded()
		case <-stopResolver:
			for {
				select {
				case instruction := <-resolverChannel:
					resolveInstruction(instruction)
				default:
					return
				}
			}
		}
	}
}

func resolveInstruction(instruction types.ResolveInstruction) {
	won, tiedLod := resolveAllLevels(instruction.LeftMost, instruction.TopMost)
	if won {
		// use the won value for more functionalities (e.g. update user score, etc)
		log.Printf("the entire board has been won!")
		startSnapshot()
	} else if tiedLod != -1 {
		addTie(instruction.LeftMost, instruction.TopMost, tiedLod)
	}
}

// resolveAllLevels bubbles a finished 3x3 board up through the levels.
// won is only true if the entire board was won, tiedLod is -1 if nothing is tied.
func resolveAllLevels(leftMost int, topMost int) (won bool, tiedLod int) {
	b := atomic.LoadUint32(boardAt(leftMost, topMost))
	if boardTied(b) {
		return false, 0
	}
	if boardOwner(b) == 0 {
		return false, -1
	}

	// lod 1 win marks lod 2 cell, lod 2 win marks lod 3 cell, etc.
	for lod := 1; lod < 6; lod++ {
		x, y := leftMost/pow3(lod+1), topMost/pow3(lod+1)
		if lod < 5 && areaOwner(lod+1, x, y) != types.EMPTY {
			return false, -1 // already resolved, and so is everything above it
		}

		winner, tied := resolveGame(x*3, y*3, lod)
		if tied {
			return false, lod
		}
		if winner == types.EMPTY {
			return false, -1 // No more wins to bubble up
		}
		if lod == 5 {
			atomic.StoreInt32(&GameWon, 1)
			return true, -1 // Entire board won
		}
		fillArea(x, y, lod+1, winner)
	}

	return false, -1
}

// fillArea gives a cell of the given level (2 to 5), and everything below it, to value.
// Goes top to bottom: when winning, the area is closed before its boards are overwritten.
// When clearing, a board only opens after all the levels above it did.
func fillArea(x int, y int, topLod int, value types.CellState) {
	for lod := topLod; lod >= 1; lod-- {
		side := pow3(topLod - lod)
		size := sizeAtLod(lod)
		for cy := y * side; cy < (y+1)*side; cy++ {
			for cx := x * side; cx < (x+1)*side; cx++ {
				index := idx_raw(cx, cy, size)
				if lod == 1 {
					atomic.StoreUint32(&boards[index], ownedBoard(uint32(value)))
				} else {
					atomic.StoreUint32(&grids[lod][index], uint32(value))
				}
			}
		}
	}
}

// resolveGame checks the 3x3 game at the given level (1 to 5). It's only tied when all
// 9 areas are owned: an area that is still being played, or waiting for a reset, can be won.
func resolveGame(leftMost int, topMost int, lod int) (winner types.CellState, tied bool) {
	var game board
	for cell := range 9 {
		game |= uint32(areaOwner(lod, leftMost+cell%3, topMost+cell/3)) << (cell * 2)
	}
	for _, team := range []types.CellState{types.RED_CELL, types.BLUE_CELL} {
		if hasLine(game, uint32(team)) {
			return team, false
		}
	}
	return types.EMPTY, boardMoves(game) == 9
}

func addTie(leftMost int, topMost int, lod int) {
	// snap to the tied area, so that each area is only queued once
	side := pow3(lod + 1)
	tie := types.TiedInstruction{
		LeftMost:  leftMost / side * side,
		TopMost:   topMost / side * side,
		Lod:       lod,
		CreatedAt: time.Now().UnixMilli(),
	}
	for i, other := range tiedBuffer {
		if other.LeftMost == tie.LeftMost && other.TopMost == tie.TopMost && other.Lod == tie.Lod {
			tiedBuffer[i] = tie
			return
		}
	}
	tiedBuffer = append(tiedBuffer, tie)
}

func processExpiredTies() {
	now := time.Now().UnixMilli()
	activeTies := make([]types.TiedInstruction, 0, len(tiedBuffer))

	for _, tie := range tiedBuffer {
		if now-tie.CreatedAt < _TIE_EXPIRATION_MS_ {
			activeTies = append(activeTies, tie)
			continue
		}
		clearTie(tie)
	}

	tiedBuffer = activeTies
}

// clearTie empties the tied area, unless it isn't tied anymore: it may have been won as
// part of a larger area, or already cleared and played again.
func clearTie(tie types.TiedInstruction) {
	if tie.Lod == 0 {
		target := boardAt(tie.LeftMost, tie.TopMost)
		if b := atomic.LoadUint32(target); boardTied(b) && atomic.CompareAndSwapUint32(target, b, 0) {
			unsavedChanges.Add(1)
		}
		return
	}

	x, y := tie.LeftMost/pow3(tie.Lod+1), tie.TopMost/pow3(tie.Lod+1)
	// if a larger area was won, all the cells in here have the same owner and aren't tied
	if _, tied := resolveGame(x*3, y*3, tie.Lod); !tied {
		return
	}

	if tie.Lod < 5 {
		fillArea(x, y, tie.Lod+1, types.EMPTY)
	} else {
		// Entire board tie reset
		for i := range 9 {
			fillArea(i%3, i/3, 5, types.EMPTY)
		}
	}
	unsavedChanges.Add(1)
}

// resolvePending finishes what was not resolved yet when a snapshot was taken.
func resolvePending() {
	queued := map[types.TiedInstruction]bool{}
	for _, tie := range tiedBuffer {
		side := pow3(tie.Lod + 1)
		queued[types.TiedInstruction{LeftMost: tie.LeftMost / side * side, TopMost: tie.TopMost / side * side, Lod: tie.Lod}] = true
	}
	queueTie := func(x int, y int, lod int) {
		tie := types.TiedInstruction{LeftMost: x * pow3(lod+1), TopMost: y * pow3(lod+1), Lod: lod}
		if !queued[tie] {
			tie.CreatedAt = time.Now().UnixMilli()
			tiedBuffer = append(tiedBuffer, tie)
		}
	}

	for i := range boards {
		if boardTied(boards[i]) {
			queueTie(i%_BOARD_SIZE_, i/_BOARD_SIZE_, 0)
		}
	}
	for lod := 1; lod < 6; lod++ {
		size := sizeAtLod(lod) / 3
		for i := range size * size {
			x, y := i%size, i/size
			if lod < 5 && areaOwner(lod+1, x, y) != types.EMPTY {
				continue
			}
			winner, tied := resolveGame(x*3, y*3, lod)
			if tied {
				queueTie(x, y, lod)
			} else if winner != types.EMPTY && lod == 5 {
				atomic.StoreInt32(&GameWon, 1)
			} else if winner != types.EMPTY {
				fillArea(x, y, lod+1, winner)
			}
		}
	}
}
