package auth

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := limiter{max: 3, window: 50 * time.Millisecond}
	for i := range 5 {
		if got, want := l.take("a"), i < 3; got != want {
			t.Errorf("attempt %d: got %v", i, got)
		}
	}
	if !l.take("b") {
		t.Error("keys must not share attempts")
	}
	l.reset("a")
	if !l.take("a") {
		t.Error("refused after a reset")
	}
	l.take("a")
	l.take("a")
	time.Sleep(60 * time.Millisecond)
	if !l.take("a") {
		t.Error("refused after the window")
	}
}
