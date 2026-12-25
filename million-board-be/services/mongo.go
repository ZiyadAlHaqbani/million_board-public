package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"million_board/types"
	"time"

	"github.com/klauspost/compress/zstd"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type _MONGO_CLIENT_ struct {
	client            *mongo.Client
	connection_string string
}

var Mongo _MONGO_CLIENT_

var ErrNameTaken = errors.New("player name is already taken")
var ErrQuotaExhausted = errors.New("player has no plays left")

// const PlayerQuota = 1000 * 60 * 60 * 2
const PlayerQuota = 1000 * 60 * 60 * 2
const PlayerQuotaLimit = 10

func ConnectMongo(connection_string string) error {
	api := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(connection_string).SetServerAPIOptions(api)

	client, err := mongo.Connect(opts)
	if err != nil {
		return err
	}

	// Wait up to 5 seconds to confirm connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping mongodb: %w", err)
	}

	Mongo = _MONGO_CLIENT_{
		client:            client,
		connection_string: connection_string,
	}

	return Mongo.ensureIndexes()
}

func (_mongo *_MONGO_CLIENT_) ensureIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := _mongo.client.Database("million_board").Collection("active_users")

	// Create TTL index on 'lastSeen' field (expires after 5 minutes)
	indexModel := mongo.IndexModel{
		Keys:    bson.M{"lastSeen": 1},
		Options: options.Index().SetExpireAfterSeconds(300),
	}

	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Printf("Warning: failed to create TTL index for active_users: %v", err)
	}

	users := _mongo.client.Database("million_board").Collection("users")
	_, err = users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.M{"Name": 1},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		// fails if there are already players with the same name, they have to be renamed first
		log.Printf("Warning: failed to create unique index for player names, duplicates are possible: %v", err)
	}

	return nil
}

func (_mongo *_MONGO_CLIENT_) AddNewPlayer(player *types.Player) error {
	ctx := context.TODO()

	users := _mongo.client.Database("million_board").Collection("users")
	ephemeral := _mongo.client.Database("million_board").Collection("ephemeral")

	// 1. Ensure Player has an ID
	if player.ID.IsZero() {
		player.ID = bson.NewObjectID()
	}

	// 2. Insert the static Player document
	if _, err := users.InsertOne(ctx, player); mongo.IsDuplicateKeyError(err) {
		return ErrNameTaken
	} else if err != nil {
		return fmt.Errorf("failed to insert player: %w", err)
	}

	// 3. Insert the initial Ephemeral state
	initialEphemeral := types.PlayerEphemeral{
		ID:           player.ID,
		CellsPlayed:  0,
		LastPlayTime: 0,
	}

	if _, err := ephemeral.InsertOne(ctx, initialEphemeral); err != nil {
		// Manual rollback to simulate atomicity since standalone databases don't support transactions
		_, _ = users.DeleteOne(ctx, bson.M{"_id": player.ID})
		return fmt.Errorf("failed to insert ephemeral state: %w", err)
	}

	log.Printf("Player %q registered with ID: %v", player.Name, player.ID.Hex())
	return nil
}

func (_mongo *_MONGO_CLIENT_) CheckPlayer(name string) (bool, error) {
	mongo_client := _mongo.client
	users := mongo_client.Database("million_board").Collection("users")
	filter := bson.D{
		{Key: "Name", Value: name},
	}
	result := users.FindOne(context.TODO(), filter)

	// only need to check the error, the contents of the user don't matter
	err := result.Err()
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (_mongo *_MONGO_CLIENT_) GetPlayer(name string) (types.Player, error) {
	mongo_client := _mongo.client
	users := mongo_client.Database("million_board").Collection("users")
	filter := bson.D{{Key: "Name", Value: name}}

	player := types.Player{}
	err := users.FindOne(context.TODO(), filter).Decode(&player)
	return player, err
}

// Does nothing if the stored hash isn't oldHash anymore.
func (_mongo *_MONGO_CLIENT_) ReplacePasswordHash(playerID bson.ObjectID, oldHash string, newHash string) error {
	users := _mongo.client.Database("million_board").Collection("users")
	_, err := users.UpdateOne(context.TODO(),
		bson.M{"_id": playerID, "PasswordHash": oldHash},
		bson.M{"$set": bson.M{"PasswordHash": newHash}},
	)
	return err
}

func compressZstdBest(src []byte) []byte {
	enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBestCompression))
	return enc.EncodeAll(src, make([]byte, 0, len(src)))
}

// this function must not be called frequently, it must be called from a dedicated thread
// and not a handler's routine. levels are the packed bytes of levels 0 to 5.
func (_mongo *_MONGO_CLIENT_) StoreGridSnapshot(levels [6][]byte, tiedInstructions []types.TiedInstruction) error {
	tiedBytes, err := json.Marshal(tiedInstructions)
	if err != nil {
		return err
	}

	snapshot := types.GameStateSnapshot{
		TimeStamp:             time.Now().UnixMilli(),
		Level_0_Packed_Zstd:   compressZstdBest(levels[0]),
		Level_1_Packed_Zstd:   compressZstdBest(levels[1]),
		Level_2_Packed_Zstd:   compressZstdBest(levels[2]),
		Level_3_Packed_Zstd:   compressZstdBest(levels[3]),
		Level_4_Packed_Zstd:   compressZstdBest(levels[4]),
		Level_5_Packed_Zstd:   compressZstdBest(levels[5]),
		TiedCells_Packed_Zstd: compressZstdBest(tiedBytes),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	collection := _mongo.client.Database("million_board").Collection("snapshots")
	_, err = collection.InsertOne(ctx, snapshot)
	return err
}

func (_mongo *_MONGO_CLIENT_) RetrieveLastSnapshot() (types.GameStateSnapshot, error) {
	collection := _mongo.client.Database("million_board").Collection("snapshots")

	opts := options.FindOne().SetSort(bson.D{{Key: "TimeStamp", Value: -1}})

	snapshot := types.GameStateSnapshot{}
	err := collection.FindOne(context.TODO(), bson.D{}, opts).
		Decode(&snapshot)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return types.GameStateSnapshot{}, nil
		}
		return types.GameStateSnapshot{}, err
	}

	return snapshot, nil
}

func (_mongo *_MONGO_CLIENT_) Disconnect() {
	if _mongo.client != nil {
		if err := _mongo.client.Disconnect(context.TODO()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		} else {
			log.Println("Disconnected from MongoDB successfully.")
		}
	}
}

func (_mongo *_MONGO_CLIENT_) GetPlayerEphemeral(playerID bson.ObjectID) (types.PlayerEphemeral, error) {
	collection := _mongo.client.Database("million_board").Collection("ephemeral")
	filter := bson.D{{Key: "_id", Value: playerID}}

	ephemeral := types.PlayerEphemeral{}
	err := collection.FindOne(context.TODO(), filter).Decode(&ephemeral)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return types.PlayerEphemeral{}, fmt.Errorf("ephemeral record not found")
		}
		return types.PlayerEphemeral{}, err
	}

	return ephemeral, nil
}

// Checks if the player is allowed to play currently. Their quota resets once the window has passed.
// Returns (canPlay, playsRemaining, error)
func (_mongo *_MONGO_CLIENT_) CheckPlayerQuota(playerID bson.ObjectID) (bool, int, error) {
	ephemeral, err := _mongo.GetPlayerEphemeral(playerID)
	if err != nil {
		return false, 0, err
	}

	now := time.Now().UnixMilli()
	resetIntervalMs := int64(PlayerQuota) // Configured player quota

	if now-ephemeral.LastPlayTime > resetIntervalMs {
		// Quota window has expired, they can play.
		return true, PlayerQuotaLimit, nil
	}

	playsRemaining := PlayerQuotaLimit - ephemeral.CellsPlayed
	if playsRemaining < 0 {
		playsRemaining = 0
	}

	return ephemeral.CellsPlayed < PlayerQuotaLimit, playsRemaining, nil
}

func (_mongo *_MONGO_CLIENT_) UpdateActivePlayerState(playerID bson.ObjectID) error {
	collection := _mongo.client.Database("million_board").Collection("active_users")

	filter := bson.M{"_id": playerID}
	update := bson.M{
		"$set": bson.M{
			"lastSeen":  time.Now(), // Using ISODate for TTL index support
			"updatedAt": time.Now().UnixMilli(),
		},
	}
	opts := options.UpdateOne().SetUpsert(true)

	_, err := collection.UpdateOne(context.TODO(), filter, update, opts)
	return err
}

func (_mongo *_MONGO_CLIENT_) GetActivePlayerCount() int {
	collection := _mongo.client.Database("million_board").Collection("active_users")
	count, err := collection.CountDocuments(context.TODO(), bson.M{})
	if err != nil {
		log.Printf("error counting active players: %v", err)
		return 0
	}
	return int(count)
}

// Quota is one play taken from a player's current window.
type Quota struct {
	PlaysRemaining int
	windowStart    int64
}

// Takes one play from the quota, and starts a new window if the last one has passed.
// Every step is a single conditional update, so parallel requests can't exceed the limit.
// Returns ErrQuotaExhausted if there are no plays left.
func (_mongo *_MONGO_CLIENT_) ConsumePlayerQuota(playerID bson.ObjectID) (Quota, error) {
	collection := _mongo.client.Database("million_board").Collection("ephemeral")
	ctx := context.TODO()
	now := time.Now().UnixMilli()

	result, err := collection.UpdateOne(ctx,
		bson.M{"_id": playerID, "LastPlayTime": bson.M{"$lt": now - int64(PlayerQuota)}},
		bson.M{"$set": bson.M{"CellsPlayed": 1, "LastPlayTime": now}},
	)
	if err != nil {
		return Quota{}, err
	}
	if result.MatchedCount == 1 {
		return Quota{PlaysRemaining: PlayerQuotaLimit - 1, windowStart: now}, nil
	}

	ephemeral := types.PlayerEphemeral{}
	err = collection.FindOneAndUpdate(ctx,
		bson.M{"_id": playerID, "CellsPlayed": bson.M{"$lt": PlayerQuotaLimit}},
		bson.M{"$inc": bson.M{"CellsPlayed": 1}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&ephemeral)
	if err == mongo.ErrNoDocuments {
		return Quota{}, ErrQuotaExhausted
	}
	if err != nil {
		return Quota{}, err
	}
	return Quota{PlaysRemaining: PlayerQuotaLimit - ephemeral.CellsPlayed, windowStart: ephemeral.LastPlayTime}, nil
}

// Gives back a play that ended up being rejected, unless its window is already over.
func (_mongo *_MONGO_CLIENT_) RefundPlayerQuota(playerID bson.ObjectID, quota Quota) error {
	collection := _mongo.client.Database("million_board").Collection("ephemeral")
	_, err := collection.UpdateOne(context.TODO(),
		bson.M{"_id": playerID, "LastPlayTime": quota.windowStart, "CellsPlayed": bson.M{"$gt": 0}},
		bson.M{"$inc": bson.M{"CellsPlayed": -1}},
	)
	return err
}
