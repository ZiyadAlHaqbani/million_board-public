package game

import (
	"math/bits"
	"million_board/types"
)

// A board is one 3x3 game packed into a single uint32, so that a move (checking the
// turn, taking the cell, claiming the win) is one compare-and-swap:
//
//	bits  0-17: the 9 cells, 2 bits each (EMPTY, RED_CELL, BLUE_CELL), row by row
//	bits 18-19: the team that made the first move
//	bits 20-21: the team that owns the whole board, once it is won
type board = uint32

const (
	cellsMask    board = 1<<18 - 1
	starterShift       = 18
	ownerShift         = 20
	lowBits      board = 0x15555 // the low bit of each of the 9 cells
)

var winningLines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // rows
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // columns
	{0, 4, 8}, {2, 4, 6}, // diagonals
}

func boardCell(b board, cell int) uint32 { return b >> (cell * 2) & 3 }
func boardStarter(b board) uint32        { return b >> starterShift & 3 }
func boardOwner(b board) uint32          { return b >> ownerShift & 3 }

// a board that is won: every cell belongs to the winner
func ownedBoard(team uint32) board {
	if team == 0 {
		return 0
	}
	return team*lowBits | team<<starterShift | team<<ownerShift
}

func boardMoves(b board) int {
	return bits.OnesCount32((b | b>>1) & lowBits)
}

func boardTied(b board) bool {
	return boardOwner(b) == 0 && boardMoves(b) == 9
}

func hasLine(b board, team uint32) bool {
	for _, line := range winningLines {
		if boardCell(b, line[0]) == team && boardCell(b, line[1]) == team && boardCell(b, line[2]) == team {
			return true
		}
	}
	return false
}

// the team whose turn it is, NON if nobody has played yet
func nextTeam(b board) uint32 {
	starter := boardStarter(b)
	if starter == 0 || boardMoves(b)%2 == 0 {
		return starter
	}
	return 3 - starter
}

// applyMove returns the board after the move, or the reason it isn't allowed.
func applyMove(b board, cell int, team types.PlayerTeam) (board, MoveResult) {
	t := uint32(team)
	if boardOwner(b) != 0 {
		return b, MoveAreaResolved
	}
	if boardCell(b, cell) != 0 {
		return b, MoveCellOccupied
	}
	if next := nextTeam(b); next != 0 && next != t {
		return b, MoveNotYourTurn
	}

	if boardStarter(b) == 0 {
		b |= t << starterShift
	}
	b |= t << (cell * 2)
	if hasLine(b, t) {
		b = ownedBoard(t)
	}
	return b, MovePlayed
}

// the value of a board as a cell of level 1, as stored in snapshots
func boardToLevel1(b board) uint32 {
	if owner := boardOwner(b); owner != 0 {
		return owner
	}
	if starter := boardStarter(b); starter != 0 {
		return starter + 2
	}
	return 0
}

// boardFromLevels rebuilds a board from the cells and the level 1 value of a snapshot.
// Snapshots taken by older versions can hold a finished line that wasn't resolved yet.
func boardFromLevels(cells board, level1 uint32) board {
	cells &= cellsMask
	if level1 == uint32(types.RED_CELL) || level1 == uint32(types.BLUE_CELL) {
		return ownedBoard(level1)
	}
	if cells == 0 {
		return 0
	}
	for _, team := range []types.PlayerTeam{types.RED_TEAM, types.BLUE_TEAM} {
		if hasLine(cells, uint32(team)) {
			return ownedBoard(uint32(team))
		}
	}

	starter := level1 - 2
	if starter != uint32(types.RED_TEAM) && starter != uint32(types.BLUE_TEAM) {
		// not recorded, assume it was the first team on the board
		starter = cells >> (bits.TrailingZeros32(cells) &^ 1) & 3
	}
	return cells | starter<<starterShift
}
