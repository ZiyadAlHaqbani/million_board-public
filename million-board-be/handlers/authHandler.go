package handlers

import (
	"encoding/json"
	"io"
	"million_board/auth"
	"million_board/services"
	"million_board/types"
	"net/http"
)

func HandleRegister(w http.ResponseWriter, r *http.Request) {

	reqBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "خطأ في معالجة البيانات", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var request types.RegisterRequest
	err = json.Unmarshal(reqBytes, &request)
	if err != nil {
		http.Error(w, "البيانات المدخلة غير صحيحة", http.StatusBadRequest)
		return
	}

	if CheckForNilFields_shallow(&request) || *request.Name == "" || *request.Password == "" {
		http.Error(w, "البيانات المدخلة ناقصة", http.StatusBadRequest)
		return
	}

	msg, _, err := auth.RegisterPlayer(*request.Name, *request.Password, clientAddress(r))
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrTooManyAttempts {
			status = http.StatusTooManyRequests
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.Write([]byte(msg))
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	reqBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "خطأ في معالجة البيانات", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var request types.LoginRequest
	err = json.Unmarshal(reqBytes, &request)
	if err != nil {
		http.Error(w, "البيانات المدخلة غير صحيحة", http.StatusBadRequest)
		return
	}

	if CheckForNilFields_shallow(&request) || *request.Name == "" || *request.Password == "" {
		http.Error(w, "البيانات المدخلة ناقصة", http.StatusBadRequest)
		return
	}

	token, err := auth.LoginPlayer(*request.Name, *request.Password, clientAddress(r))
	if err == auth.ErrTooManyAttempts {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	tokenJson, err := json.Marshal(token)
	if err != nil {
		http.Error(w, "عذراً، فشل في إصدار هوية الدخول", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(tokenJson)
}

func VerifyToken(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "ترويسة 'Authorization' مفقودة", http.StatusUnauthorized)
		return
	}

	claim, err := auth.VerifyToken(authHeader)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	player, err := services.Mongo.GetPlayer(claim.Name)
	if err != nil {
		http.Error(w, "تعذر الوصول لبيانات الملف الشخصي", http.StatusInternalServerError)
		return
	}

	playerJson, err := json.Marshal(player)
	if err != nil {
		http.Error(w, "فشل في معالجة بيانات الملف الشخصي", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(playerJson)
}
