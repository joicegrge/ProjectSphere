package security

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAttemptLimiter(t *testing.T) {
	limiter := NewAttemptLimiter(2, 50*time.Millisecond)

	if !limiter.Take("a") || !limiter.Take("a") {
		t.Fatal("the first two attempts must be allowed")
	}
	if limiter.Take("a") {
		t.Error("the third attempt must be blocked")
	}
	if !limiter.Take("b") {
		t.Error("another key must not be affected")
	}

	limiter.Refund("a")
	if !limiter.Take("a") {
		t.Error("a refunded attempt must be usable again")
	}
	limiter.Reset("a")
	if !limiter.Take("a") || !limiter.Take("a") {
		t.Error("a reset key must start from zero")
	}

	time.Sleep(60 * time.Millisecond)
	if !limiter.Take("a") {
		t.Error("attempts must be allowed again after the window")
	}
}

// TestAttemptLimiterParallel checks that parallel requests cannot pass the limit.
func TestAttemptLimiterParallel(t *testing.T) {
	limiter := NewAttemptLimiter(5, time.Minute)
	var allowed atomic.Int32
	var group sync.WaitGroup

	for range 100 {
		group.Go(func() {
			if limiter.Take("a") {
				allowed.Add(1)
			}
		})
	}
	group.Wait()

	if allowed.Load() != 5 {
		t.Errorf("allowed = %d, want 5", allowed.Load())
	}
}
