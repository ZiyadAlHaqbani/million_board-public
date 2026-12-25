package middleware

import (
	"million_board/auth"
	"million_board/services"
	"net/http"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// players that were updated in the last minute. The clients poll several times a second,
// and a player only stops being active after 5 minutes.
var recentlyTracked sync.Map

func trackActivePlayer(id bson.ObjectID) {
	if _, tracked := recentlyTracked.LoadOrStore(id, true); tracked {
		return
	}
	time.AfterFunc(time.Minute, func() { recentlyTracked.Delete(id) })
	// update active player state in background
	go services.Mongo.UpdateActivePlayerState(id)
}

func ActivePlayerTrackingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ping" {
			next.ServeHTTP(w, r)
			return
		}

		// Light check, doesn't shut down the handler if token is invalid
		token := r.Header.Get("Authorization")
		if token != "" {
			claim, err := auth.VerifyToken(token)
			if err == nil {
				if oid, err := bson.ObjectIDFromHex(claim.ID); err == nil {
					trackActivePlayer(oid)
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}
