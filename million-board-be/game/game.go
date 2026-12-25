package game

import (
	"million_board/types"
	"sync/atomic"
)

const _GRID_SIZE_ = 729  // cells per side
const _BOARD_SIZE_ = 243 // 3x3 games per side

// boards hold levels 0 and 1. Players write them, only through compare-and-swap.
var boards [_BOARD_SIZE_ * _BOARD_SIZE_]board

// grids hold the owners of the areas of levels 2 to 5 (0 and 1 are nil, see boards).
// Players only read them, the resolver routine is the only writer.
var grids [6][]uint32

var GameWon int32 = 0 // 0: ongoing, 1: won

func init() {
	for lod := 2; lod < 6; lod++ {
		size := sizeAtLod(lod)
		grids[lod] = make([]uint32, size*size)
	}
}

type MoveResult int

const (
	MovePlayed MoveResult = iota
	MoveOutOfBounds
	MoveAreaResolved
	MoveCellOccupied
	MoveNotYourTurn
)

func (r MoveResult) Message() string {
	switch r {
	case MovePlayed:
		return "نُفذت الحركة بنجاح"
	case MoveOutOfBounds:
		return "الإحداثيات خارج نطاق اللعب"
	case MoveAreaResolved:
		return "لا يمكنك اللعب هنا، فقد حُسمت هذه المنطقة"
	case MoveCellOccupied:
		return "هذه الخانة مشغولة مسبقاً"
	default:
		return "لقد لعب فريقك للتو، انتظر دور الفريق المنافس"
	}
}

// every cell is stored in 2 bits, returns nil if the frustum isn't within the grid
func GetUpdatedGrid_BitPacked(frustum types.Frustum) []uint8 {
	// position and size are compared separately, their sum can overflow
	if frustum.X < 0 || frustum.Y < 0 || frustum.Width < 0 || frustum.Height < 0 ||
		frustum.X > _GRID_SIZE_ || frustum.Y > _GRID_SIZE_ ||
		frustum.Width > _GRID_SIZE_-frustum.X || frustum.Height > _GRID_SIZE_-frustum.Y {
		return nil
	}

	// Each byte holds 4 cells (2 bits each). Round up for odd counts.
	bitPackedCells := make([]uint8, (frustum.Width*frustum.Height+3)/4)

	cellIndex := 0
	for y := frustum.Y; y < frustum.Y+frustum.Height; y++ {
		for x := frustum.X; x < frustum.X+frustum.Width; x++ {
			cellValue := boardCell(atomic.LoadUint32(boardAt(x, y)), cellInBoard(x, y))
			bitPackedCells[cellIndex/4] |= uint8(cellValue << ((cellIndex % 4) * 2))
			cellIndex++
		}
	}

	return bitPackedCells
}

// CheckMove tells what PlayCell would answer right now, without playing.
func CheckMove(x int, y int, team types.PlayerTeam) MoveResult {
	if !checkPoint(x, y, _GRID_SIZE_, _GRID_SIZE_) {
		return MoveOutOfBounds
	}
	if areaResolved(x, y) {
		return MoveAreaResolved
	}
	_, result := applyMove(atomic.LoadUint32(boardAt(x, y)), cellInBoard(x, y), team)
	return result
}

func PlayCell(x int, y int, team types.PlayerTeam, userID string) MoveResult {
	if !checkPoint(x, y, _GRID_SIZE_, _GRID_SIZE_) {
		return MoveOutOfBounds
	}

	target := boardAt(x, y)
	for {
		if areaResolved(x, y) {
			return MoveAreaResolved
		}

		current := atomic.LoadUint32(target)
		next, result := applyMove(current, cellInBoard(x, y), team)
		if result != MovePlayed {
			return result
		}
		if !atomic.CompareAndSwapUint32(target, current, next) {
			continue // someone else changed this board first, check the rules again
		}

		unsavedChanges.Add(1)
		if boardOwner(next) != 0 || boardTied(next) {
			// only finished boards can change the levels above
			resolverChannel <- types.ResolveInstruction{LeftMost: x / 3 * 3, TopMost: y / 3 * 3, UserID: userID}
		}
		return MovePlayed
	}
}

// is the cell part of an area that was won at level 2 or higher
func areaResolved(x int, y int) bool {
	for lod := 5; lod >= 2; lod-- {
		if areaOwner(lod, x/pow3(lod), y/pow3(lod)) != types.EMPTY {
			return true
		}
	}
	return false
}

// owner of a cell of the given level (1 to 5), in that level's coordinates
func areaOwner(lod int, x int, y int) types.CellState {
	size := sizeAtLod(lod)
	if lod == 1 {
		return types.CellState(boardOwner(atomic.LoadUint32(&boards[idx_raw(x, y, size)])))
	}
	return types.CellState(atomic.LoadUint32(&grids[lod][idx_raw(x, y, size)]))
}

func boardAt(x int, y int) *board {
	return &boards[idx_raw(x/3, y/3, _BOARD_SIZE_)]
}

func cellInBoard(x int, y int) int {
	return y%3*3 + x%3
}

func pow3(exp int) int {
	result := 1
	for range exp {
		result *= 3
	}
	return result
}

func sizeAtLod(lod int) int {
	return _GRID_SIZE_ / pow3(lod)
}

func idx_raw(x int, y int, width int) int {
	return y*width + x
}

func checkPoint(x int, y int, width int, height int) bool {
	return !(x < 0 || x >= width || y < 0 || y >= height)
}
