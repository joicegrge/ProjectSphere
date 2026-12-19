package security

import (
	"sync"
	"time"
)

// cleanUpSize is the number of keys after which expired ones are removed.
const cleanUpSize = 10_000

// AttemptLimiter allows a fixed number of attempts per key in a time window. It
// slows down attackers who guess passwords.
//
// The counters are kept in memory, which is right for one server. With several
// servers they would have to move to a shared store such as Redis.
type AttemptLimiter struct {
	mu       sync.Mutex // requests run in parallel, so access must be protected
	max      int
	window   time.Duration
	attempts map[string]attemptCounter
}

type attemptCounter struct {
	count   int
	resetAt time.Time
}

// NewAttemptLimiter allows max attempts per key in each window.
func NewAttemptLimiter(max int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{max: max, window: window, attempts: make(map[string]attemptCounter)}
}

// Take uses one attempt and reports whether it was still allowed. It counts
// before the password is checked, so many parallel requests cannot slip through.
func (l *AttemptLimiter) Take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if len(l.attempts) >= cleanUpSize {
		for k, counter := range l.attempts {
			if now.After(counter.resetAt) {
				delete(l.attempts, k)
			}
		}
	}

	counter := l.attempts[key]
	if now.After(counter.resetAt) {
		counter = attemptCounter{resetAt: now.Add(l.window)}
	}
	if counter.count >= l.max {
		return false
	}
	counter.count++
	l.attempts[key] = counter
	return true
}

// Refund gives one attempt back, after a correct password.
func (l *AttemptLimiter) Refund(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if counter, ok := l.attempts[key]; ok && counter.count > 0 {
		counter.count--
		l.attempts[key] = counter
	}
}

// Reset forgets all attempts of a key.
func (l *AttemptLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
