package types

import "go.mongodb.org/mongo-driver/v2/bson"

type Player struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string        `bson:"Name"`
	PasswordHash string        `bson:"PasswordHash" json:"-"`
	Team         string        `bson:"Team"`
	CreatedAt    int64         `bson:"CreatedAt"`
}

type PlayerEphemeral struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	CellsPlayed  int           `bson:"CellsPlayed" json:"cells_played"`
	LastPlayTime int64         `bson:"LastPlayTime" json:"last_play_time"`
}

type PlayerClaim struct {
	ID        string `json:"id"`
	Name      string `json:"Name"`
	CreatedAt int64  `json:"CreatedAt"`
}

type Token struct {
	Value string `json:"value"`
}

type Claims struct {
	PlayerClaim PlayerClaim `json:"PlayerClaim"`
	IssuedAt    int64       `json:"IssuedAt"`
}
