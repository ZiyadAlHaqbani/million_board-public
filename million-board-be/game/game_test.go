package game

import (
	"encoding/json"
	"math/rand"
	"million_board/types"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

const red, blue = types.RED_TEAM, types.BLUE_TEAM

// empties the state, the tests drive the resolver themselves unless they start it
func reset(t testing.TB) {
	t.Helper()
	for i := range boards {
		atomic.StoreUint32(&boards[i], 0)
	}
	for lod := 2; lod < 6; lod++ {
		clear(grids[lod])
	}
	tiedBuffer = nil
	GameWon = 0
	unsavedChanges.Store(0)
	resolverChannel = make(chan types.ResolveInstruction, 1024)
	stopResolver = make(chan struct{})
	resolverDone = make(chan struct{})
}

func resolveQueued() {
	for len(resolverChannel) > 0 {
		resolveInstruction(<-resolverChannel)
	}
}

func play(t *testing.T, x, y int, team types.PlayerTeam, want MoveResult) {
	t.Helper()
	if got := PlayCell(x, y, team, ""); got != want {
		t.Fatalf("(%d, %d) team %d: got result %d, want %d", x, y, team, got, want)
	}
}

func cellAt(x, y int) uint32 { return boardCell(atomic.LoadUint32(boardAt(x, y)), cellInBoard(x, y)) }

// team opens and wins with the top row
func winBoard(t *testing.T, x, y int, team types.PlayerTeam) {
	t.Helper()
	other := 3 - team
	play(t, x, y, team, MovePlayed)
	play(t, x, y+1, other, MovePlayed)
	play(t, x+1, y, team, MovePlayed)
	play(t, x+1, y+1, other, MovePlayed)
	play(t, x+2, y, team, MovePlayed)
}

func tieBoard(t *testing.T, x, y int) {
	t.Helper()
	team := red
	for _, cell := range []int{0, 1, 2, 4, 3, 5, 7, 6, 8} {
		play(t, x+cell%3, y+cell/3, team, MovePlayed)
		team = 3 - team
	}
}

func TestRules(t *testing.T) {
	reset(t)
	play(t, -1, 0, red, MoveOutOfBounds)
	play(t, 0, 729, red, MoveOutOfBounds)
	play(t, 0, 0, red, MovePlayed)
	play(t, 0, 0, blue, MoveCellOccupied)
	play(t, 1, 0, red, MoveNotYourTurn)
	play(t, 3, 0, red, MovePlayed) // another board
	play(t, 0, 1, blue, MovePlayed)
	play(t, 1, 0, red, MovePlayed)
	play(t, 1, 1, blue, MovePlayed)
	play(t, 2, 0, red, MovePlayed)
	// won right away, without waiting for the resolver
	play(t, 2, 1, blue, MoveAreaResolved)
	if cellAt(2, 2) != uint32(red) {
		t.Error("a won board must be filled")
	}
}

func TestWinsBubbleUp(t *testing.T) {
	reset(t)
	for i := range 3 {
		winBoard(t, i*3, 0, blue)
	}
	resolveQueued()
	if areaOwner(2, 0, 0) != types.BLUE_CELL || cellAt(8, 8) != uint32(blue) {
		t.Fatal("level 2 area wasn't won and filled")
	}
	play(t, 5, 5, red, MoveAreaResolved)

	// on every level red already has the 2 other areas of the top row
	reset(t)
	for lod := 5; lod >= 1; lod-- {
		fillArea(1, 0, lod, types.RED_CELL)
		fillArea(2, 0, lod, types.RED_CELL)
	}
	winBoard(t, 0, 0, red)
	if won, _ := resolveAllLevels(0, 0); !won || GameWon != 1 {
		t.Error("a win on every level must win the entire board")
	}
}

func TestStartedBoardsAreNotATie(t *testing.T) {
	reset(t)
	for i := 1; i < 9; i++ {
		play(t, i%3*3, i/3*3, blue, MovePlayed)
	}
	winBoard(t, 0, 0, red)
	resolveQueued()
	if len(tiedBuffer) != 0 {
		t.Fatalf("queued as a tie: %+v", tiedBuffer)
	}
}

func expireTies() {
	for i := range tiedBuffer {
		tiedBuffer[i].CreatedAt = 0
	}
	processExpiredTies()
}

func TestTiedBoardIsCleared(t *testing.T) {
	reset(t)
	tieBoard(t, 0, 0)
	resolveQueued()
	if len(tiedBuffer) != 1 {
		t.Fatalf("got %d ties, want 1", len(tiedBuffer))
	}
	processExpiredTies()
	if cellAt(0, 0) == 0 {
		t.Fatal("cleared too early")
	}
	expireTies()
	if boards[0] != 0 || len(tiedBuffer) != 0 {
		t.Fatal("the tie wasn't cleared")
	}
}

func TestStaleTieKeepsNewMoves(t *testing.T) {
	reset(t)
	play(t, 0, 0, red, MovePlayed)
	for lod := range 6 {
		tiedBuffer = append(tiedBuffer, types.TiedInstruction{Lod: lod})
	}
	expireTies()
	if cellAt(0, 0) != uint32(red) {
		t.Fatal("a stale tie erased a new move")
	}
}

func TestTiedAreaIsCleared(t *testing.T) {
	reset(t)
	for cell, owner := range []uint32{1, 2, 1, 1, 2, 2, 2, 1, 1} {
		boards[idx_raw(cell%3, cell/3, _BOARD_SIZE_)] = ownedBoard(owner)
	}
	play(t, 9, 0, red, MovePlayed) // the neighbor must be left alone
	for range 2 {
		resolveInstruction(types.ResolveInstruction{})
	}
	if len(tiedBuffer) != 1 || tiedBuffer[0].Lod != 1 {
		t.Fatalf("got ties %+v, want one at lod 1", tiedBuffer)
	}
	expireTies()
	play(t, 0, 0, red, MovePlayed)
	if cellAt(9, 0) != uint32(red) {
		t.Fatal("the neighbor was cleared")
	}
}

// two players at the same instant on every board
func collide(setup func(x, y int), offset int) (accepted []int) {
	for i := range boards {
		setup(i%_BOARD_SIZE_*3, i/_BOARD_SIZE_*3)
	}
	accepted = make([]int, len(boards))
	var results [2][]MoveResult
	var arrived [2]atomic.Int64
	var wg sync.WaitGroup
	for player := range 2 {
		results[player] = make([]MoveResult, len(boards))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range boards {
				arrived[player].Store(int64(i + 1))
				for arrived[1-player].Load() <= int64(i) {
				}
				results[player][i] = PlayCell(i%_BOARD_SIZE_*3+player*offset, i/_BOARD_SIZE_*3+1, red, "")
			}
		}()
	}
	wg.Wait()
	for i := range boards {
		for player := range 2 {
			if results[player][i] == MovePlayed {
				accepted[i]++
			}
		}
	}
	return accepted
}

func TestSimultaneousMoves(t *testing.T) {
	nothing := func(x, y int) {}
	blueOpens := func(x, y int) { PlayCell(x, y, blue, "") }
	for _, c := range []struct {
		name   string
		setup  func(x, y int)
		offset int
	}{
		{"mid game, two cells", blueOpens, 1},
		{"mid game, same cell", blueOpens, 0},
		{"first move, two cells", nothing, 1},
		{"first move, same cell", nothing, 0},
	} {
		for range 3 {
			reset(t)
			for i, n := range collide(c.setup, c.offset) {
				if n != 1 {
					t.Fatalf("%s: board %d accepted %d moves", c.name, i, n)
				}
			}
		}
	}
}

// Many players on a few boards with the resolver running, stopped under a full queue.
func TestConcurrentGame(t *testing.T) {
	reset(t)
	StartProcessing()
	var wg sync.WaitGroup
	for player := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(player)))
			for range 20_000 {
				PlayCell(rng.Intn(162), rng.Intn(162), types.PlayerTeam(1+player%2), "")
				if rng.Intn(200) == 0 {
					GetUpdatedGrid_BitPacked(types.Frustum{X: rng.Intn(81), Y: rng.Intn(81), Width: 30, Height: 30})
				}
			}
		}()
	}
	wg.Wait()
	stopped := make(chan bool)
	go func() { StopProcessing(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(20 * time.Second):
		t.Fatal("StopProcessing hangs")
	}
	if len(resolverChannel) != 0 {
		t.Error("stopped with instructions left")
	}

	for i, b := range boards {
		if boardOwner(b) != 0 {
			continue
		}
		var count [4]int
		for cell := range 9 {
			count[boardCell(b, cell)]++
		}
		starter := boardStarter(b)
		if lead := count[starter] - count[3-starter]; starter != 0 && lead != 0 && lead != 1 {
			t.Fatalf("board %d: a team played twice in a row, %v", i, count)
		}
	}

	// everything must have been resolved: doing it again changes nothing
	before, ties := captureLevels(), len(tiedBuffer)
	resolvePending()
	after := captureLevels()
	for lod := range before {
		if string(before[lod]) != string(after[lod]) {
			t.Errorf("level %d wasn't fully resolved", lod)
		}
	}
	if ties != len(tiedBuffer) {
		t.Errorf("%d ties were missed", len(tiedBuffer)-ties)
	}
}

func encode(levels [6][]byte, ties []types.TiedInstruction) types.GameStateSnapshot {
	enc, _ := zstd.NewWriter(nil)
	pack := func(b []byte) []byte { return enc.EncodeAll(b, nil) }
	tied, _ := json.Marshal(ties)
	return types.GameStateSnapshot{
		Level_0_Packed_Zstd: pack(levels[0]), Level_1_Packed_Zstd: pack(levels[1]),
		Level_2_Packed_Zstd: pack(levels[2]), Level_3_Packed_Zstd: pack(levels[3]),
		Level_4_Packed_Zstd: pack(levels[4]), Level_5_Packed_Zstd: pack(levels[5]),
		TiedCells_Packed_Zstd: pack(tied),
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	reset(t)
	play(t, 100, 100, blue, MovePlayed)
	tieBoard(t, 300, 300)
	for i := range 3 {
		winBoard(t, i*3, 0, red)
	}
	want := boards
	// taken before the resolver got to any of it
	snapshot := encode(captureLevels(), nil)

	reset(t)
	if err := DecodeSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	if boards[idx_raw(33, 33, _BOARD_SIZE_)] != want[idx_raw(33, 33, _BOARD_SIZE_)] {
		t.Error("board changed")
	}
	if areaOwner(2, 0, 0) != types.RED_CELL || cellAt(8, 8) != uint32(red) {
		t.Error("the pending win wasn't resolved")
	}
	if len(tiedBuffer) != 1 {
		t.Errorf("got %d ties, want 1", len(tiedBuffer))
	}

	snapshot.Level_3_Packed_Zstd = snapshot.Level_5_Packed_Zstd
	if DecodeSnapshot(snapshot) == nil {
		t.Error("a corrupt snapshot must be refused")
	}
}

func TestInvalidFrustum(t *testing.T) {
	const huge = 1<<63 - 1
	for _, f := range []types.Frustum{
		{X: 1, Width: huge, Height: 1}, {X: huge, Width: huge}, {Y: 1, Width: 1, Height: huge},
		{X: -1}, {X: 700, Width: 30, Height: 1},
	} {
		if GetUpdatedGrid_BitPacked(f) != nil {
			t.Errorf("%+v was accepted", f)
		}
	}
	if got := len(GetUpdatedGrid_BitPacked(types.Frustum{Width: 729, Height: 729})); got != (729*729+3)/4 {
		t.Errorf("full grid: got %d bytes", got)
	}
}
