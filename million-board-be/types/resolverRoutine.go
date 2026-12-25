package types

type ResolveInstruction struct {
	LeftMost int
	TopMost  int
	UserID   string
}

type TiedInstruction struct {
	LeftMost  int
	TopMost   int
	Lod       int
	CreatedAt int64
}

type Nonuple struct {
	TOPLEFT      CellState
	TOPMIDDLE    CellState
	TOPRIGHT     CellState
	MIDDLELEFT   CellState
	MIDDLE       CellState
	MIDDLERIGHT  CellState
	BOTTOMLEFT   CellState
	BOTTOMMIDDLE CellState
	BOTTOMRIGHT  CellState
}
