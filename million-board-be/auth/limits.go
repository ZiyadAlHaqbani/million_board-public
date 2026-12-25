package auth

import (
	"errors"
	"runtime"
	"sync"
	"time"
)

var ErrTooManyAttempts = errors.New("محاولات كثيرة، يرجى الانتظار قليلاً ثم المحاولة مجدداً")

// wrong passwords for an account from the same address
var failedLogins = limiter{max: 10, window: 5 * time.Minute}

// new accounts from the same address, every account comes with its own play quota
var registrations = limiter{max: 20, window: time.Hour}

// Hashing a password is slow on purpose. Only half of the cores can be busy with it, so
// that a flood of logins can't slow down the game.
var hashSlots = make(chan struct{}, max(1, runtime.NumCPU()/2))

// limiter allows max attempts per key, the count starts over once the window has passed.
type limiter struct {
	max    int
	window time.Duration

	mutex    sync.Mutex
	attempts map[string]attempts
}

type attempts struct {
	count int
	since time.Time
}

func (l *limiter) take(key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	now := time.Now()
	if len(l.attempts) >= 10_000 {
		for k, a := range l.attempts {
			if now.Sub(a.since) > l.window {
				delete(l.attempts, k)
			}
		}
	}
	current := l.attempts[key]
	if now.Sub(current.since) > l.window {
		current = attempts{since: now}
	}
	if current.count >= l.max {
		return false
	}
	current.count++
	if l.attempts == nil {
		l.attempts = map[string]attempts{}
	}
	l.attempts[key] = current
	return true
}

func (l *limiter) reset(key string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	delete(l.attempts, key)
}
