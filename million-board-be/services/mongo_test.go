package services

import (
	"fmt"
	"million_board/types"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Needs a throwaway database, it writes to it:
// TEST_MONGO_URI=mongodb://127.0.0.1:27099 go test ./services
func TestParallelRequests(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI is not set")
	}
	if err := ConnectMongo(uri); err != nil {
		t.Fatal(err)
	}
	defer Mongo.Disconnect()

	parallel := func(f func() bool) int {
		var succeeded atomic.Int32
		var wg sync.WaitGroup
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if f() {
					succeeded.Add(1)
				}
			}()
		}
		wg.Wait()
		return int(succeeded.Load())
	}

	name := fmt.Sprintf("test-%d", time.Now().UnixNano())
	if n := parallel(func() bool { return Mongo.AddNewPlayer(&types.Player{Name: name}) == nil }); n != 1 {
		t.Errorf("name registered %d times", n)
	}

	player, err := Mongo.GetPlayer(name)
	if err != nil {
		t.Fatal(err)
	}
	if n := parallel(func() bool { _, err := Mongo.ConsumePlayerQuota(player.ID); return err == nil }); n != PlayerQuotaLimit {
		t.Errorf("%d plays, the limit is %d", n, PlayerQuotaLimit)
	}

	ephemeral, _ := Mongo.GetPlayerEphemeral(player.ID)
	if err := Mongo.RefundPlayerQuota(player.ID, Quota{windowStart: ephemeral.LastPlayTime}); err != nil {
		t.Fatal(err)
	}
	if quota, err := Mongo.ConsumePlayerQuota(player.ID); err != nil || quota.PlaysRemaining != 0 {
		t.Errorf("after a refund: %+v, %v", quota, err)
	}
}
