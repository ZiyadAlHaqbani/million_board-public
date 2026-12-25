package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"million_board/auth"
	"million_board/config"
	"million_board/middleware"
	"million_board/types"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTokensNeedTheSecret(t *testing.T) {
	for _, secret := range []string{"", "some secret"} {
		t.Setenv("JWT_SECRET", secret)
		config.Load()
		if config.JwtSecret == "" {
			t.Fatal("no secret")
		}
		claims := base64.StdEncoding.EncodeToString(fmt.Appendf(nil, `{"PlayerClaim":{"Name":"victim"},"IssuedAt":%d}`, time.Now().Unix()))
		for _, key := range []string{"", "your-secret-key"} {
			hash := sha256.Sum256([]byte(claims + "." + key))
			if _, err := auth.VerifyToken(claims + "." + base64.StdEncoding.EncodeToString(hash[:])); err == nil {
				t.Errorf("accepted a token forged with key %q", key)
			}
		}
	}
}

func TestPasswordHashStaysPrivate(t *testing.T) {
	body, _ := json.Marshal(types.Player{PasswordHash: "private"})
	if strings.Contains(string(body), "private") {
		t.Errorf("sent to the client: %s", body)
	}
}

func TestLargeBodyIsRefused(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(strings.Repeat("a", 1<<20)))
	middleware.LimitBodyMiddleware(http.HandlerFunc(HandleRegister)).ServeHTTP(rec, req)
	if rec.Code < 400 {
		t.Errorf("got status %d", rec.Code)
	}
}

func TestClientAddress(t *testing.T) {
	for _, c := range []struct{ remote, forwarded, want string }{
		{"8.8.8.8:1", "", "8.8.8.8"},
		{"8.8.8.8:1", "1.1.1.1", "8.8.8.8"}, // not our proxy
		{"127.0.0.1:1", "", ""},
		{"127.0.0.1:1", "9.9.9.9, 1.1.1.1", "1.1.1.1"},
		{"[::1]:1", "nonsense", ""},
		{"192.168.1.5:1", "", "192.168.1.5"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		if got := clientAddress(r); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}
