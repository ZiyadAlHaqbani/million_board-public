package types

import (
	"log"
)

type Frustum struct {
	X      int
	Y      int
	Width  int
	Height int
}

type CellState uint32 //
const (
	EMPTY CellState = iota
	RED_CELL
	BLUE_CELL
	STARTED_RED
	STARTED_BLUE
	INVALID_CELL
)

var (
	teamToString = map[PlayerTeam]string{
		NON:          "NON",
		RED_TEAM:     "RED_TEAM",
		BLUE_TEAM:    "BLUE_TEAM",
		INVALID_TEAM: "INVALID_TEAM",
	}

	cellStateToString = map[CellState]string{
		EMPTY:        "EMPTY",
		RED_CELL:     "RED_CELL",
		BLUE_CELL:    "BLUE_CELL",
		STARTED_RED:  "STARTED_RED",
		STARTED_BLUE: "STARTED_BLUE",
		INVALID_CELL: "INVALID_CELL",
	}
)

func ParseCellState(str string) CellState {
	switch str {
	case "red":
		return RED_CELL
	case "blue":
		return BLUE_CELL
	case "empty":
		return EMPTY
	case "started_red":
		return STARTED_RED
	case "started_blue":
		return STARTED_BLUE
	}

	return INVALID_CELL
}

type PlayerTeam int //
const (
	NON PlayerTeam = iota
	RED_TEAM
	BLUE_TEAM
	INVALID_TEAM
)

func ParsePlayerTeam(str string) PlayerTeam {
	switch str {
	case "non":
		return NON
	case "red":
		return RED_TEAM
	case "blue":
		return BLUE_TEAM
	}

	return INVALID_TEAM
}

func TeamToString(val PlayerTeam) string {
	str, exist := teamToString[val]
	if !exist {
		log.Panicf("%d is not a valid player team value", val)
	}

	return str
}

func CellStateToString(val CellState) string {
	str, exist := cellStateToString[val]
	if !exist {
		log.Panicf("%d is not a valid cell state value", val)
	}

	return str
}

type GameStateSnapshot struct {
	Level_0_Packed_Zstd []byte `bson:"Level_0_Packed_Zstd"`
	Level_1_Packed_Zstd []byte `bson:"Level_1_Packed_Zstd"`
	Level_2_Packed_Zstd []byte `bson:"Level_2_Packed_Zstd"`
	Level_3_Packed_Zstd []byte `bson:"Level_3_Packed_Zstd"`
	Level_4_Packed_Zstd []byte `bson:"Level_4_Packed_Zstd"`
	Level_5_Packed_Zstd []byte `bson:"Level_5_Packed_Zstd"`

	TiedCells_Packed_Zstd []byte `bson:"TiedCells_Packed_Zstd"`

	TimeStamp int64 `bson:"TimeStamp"`
}
