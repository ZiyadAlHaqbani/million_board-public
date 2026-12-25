package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"million_board/game"
	"million_board/services"
	"million_board/types"
	"net/http"
	"sync/atomic"
	"time"
)

func HandlePlayCell(w http.ResponseWriter, r *http.Request) {
	player, err := checkAuth(r)
	if err != nil {
		http.Error(w, "تعذر التحقق من هوية اللاعب", http.StatusUnauthorized)
		return
	}

	reqBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "تعذرت قراءة بيانات الطلب", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var request types.SetCellRequest
	err = json.Unmarshal(reqBytes, &request)
	if err != nil {
		http.Error(w, "صيغة الطلب غير صحيحة", http.StatusBadRequest)
		return
	}

	if CheckForNilFields_shallow(&request) {
		http.Error(w, "بيانات الإحداثيات مفقودة", http.StatusBadRequest)
		return
	}

	team := types.ParsePlayerTeam(player.Team)
	canPlay, playsRemaining, err := services.Mongo.CheckPlayerQuota(player.ID)
	if err != nil {
		http.Error(w, "فشل في جلب بيانات اللاعب المؤقتة", http.StatusInternalServerError)
		return
	}
	if !canPlay {
		writeQuotaExhausted(w)
		return
	}

	// most rejected moves stop here, without touching the quota
	result := game.CheckMove(*request.X, *request.Y, team)
	if result == game.MovePlayed {
		// take the quota before playing, so that parallel requests can't exceed it
		quota, err := services.Mongo.ConsumePlayerQuota(player.ID)
		if err == services.ErrQuotaExhausted {
			writeQuotaExhausted(w)
			return
		}
		if err != nil {
			log.Printf("Failed to consume quota for player %s: %v", player.ID.Hex(), err)
			http.Error(w, "فشل في جلب بيانات اللاعب المؤقتة", http.StatusInternalServerError)
			return
		}
		playsRemaining = quota.PlaysRemaining

		result = game.PlayCell(*request.X, *request.Y, team, player.ID.Hex())
		if result != game.MovePlayed {
			// someone else was faster
			if err := services.Mongo.RefundPlayerQuota(player.ID, quota); err != nil {
				log.Printf("Failed to refund quota for player %s: %v", player.ID.Hex(), err)
			} else {
				playsRemaining++
			}
		}
	}

	writePlayCellResponse(w, types.PlayCellResponse{
		Success:        result == game.MovePlayed,
		Message:        result.Message(),
		PlaysRemaining: playsRemaining,
	})
}

func writeQuotaExhausted(w http.ResponseWriter) {
	durationStr := (time.Duration(services.PlayerQuota) * time.Millisecond).String()
	writePlayCellResponse(w, types.PlayCellResponse{
		Message: fmt.Sprintf("لقد استنفدت الحد المسموح به للعب (%d)، يرجى الانتظار %s حتى يتجدد رصيدك", services.PlayerQuotaLimit, durationStr),
	})
}

func writePlayCellResponse(w http.ResponseWriter, response types.PlayCellResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func HandleGetUpdatedGrid(w http.ResponseWriter, r *http.Request) {
	err := checkAuthLean(r)

	if err != nil {
		http.Error(w, "تعذر التحقق من هوية اللاعب", http.StatusUnauthorized)
		return
	}

	reqBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "تعذرت قراءة بيانات الطلب", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var request types.GetUpdatedGridRequest
	err = json.Unmarshal(reqBytes, &request)
	if err != nil {
		http.Error(w, "صيغة الطلب غير صحيحة", http.StatusBadRequest)
		return
	}

	if CheckForNilFields_shallow(&request) {
		http.Error(w, "بيانات الطلب غير مكتملة", http.StatusBadRequest)
		return
	}

	grid := game.GetUpdatedGrid_BitPacked(types.Frustum{
		X:      *request.X,
		Y:      *request.Y,
		Width:  *request.Width,
		Height: *request.Height,
	})

	if grid == nil {
		http.Error(w, "الإحداثيات خارج نطاق اللعب", http.StatusBadRequest)
		return
	}

	compressedGrid := CompressGzip(grid)
	w.Header().Set("Content-Encoding", "gzip")
	w.WriteHeader(http.StatusOK)
	w.Write(compressedGrid)
}

type snapshotCache struct {
	source     []uint8
	compressed []uint8
}

var compressedSnapshot atomic.Pointer[snapshotCache]

func HandleGetGridSnapshot(w http.ResponseWriter, r *http.Request) {
	snapshot := services.GetSnapshot()
	if snapshot == nil {
		http.Error(w, "تعذر الحصول على صورة للرقعة", http.StatusInternalServerError)
		return
	}

	// anyone can request this, so each snapshot is only compressed once
	cached := compressedSnapshot.Load()
	if cached == nil || &cached.source[0] != &snapshot[0] {
		cached = &snapshotCache{source: snapshot, compressed: CompressGzip(snapshot)}
		compressedSnapshot.Store(cached)
	}
	w.Header().Set("Content-Encoding", "gzip")
	w.WriteHeader(http.StatusOK)
	w.Write(cached.compressed)
}

func HandlePing(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
