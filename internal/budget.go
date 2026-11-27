package internal

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

// DailyBudget tracks how much of an upstream daily request allowance is left,
// as reported by the upstream's rate-limit headers. Background work (author
// refreshes) checks it so it can't use up the allowance that interactive
// lookups need. Hardcover's free tier allows 5,000 queries a day and reports
// what's left in x-ratelimit-daily-remaining.
type DailyBudget struct {
	mu        sync.Mutex
	remaining int       // -1 until a response has reported it
	resetAt   time.Time // when the daily allowance resets
	reserve   int       // background work pauses below this
}

// NewDailyBudget returns a budget that keeps reserve requests for interactive use.
// A reserve of 0 or less disables the check.
func NewDailyBudget(reserve int) *DailyBudget {
	return &DailyBudget{remaining: -1, reserve: reserve}
}

// Observe records the budget from a response's headers, if present.
func (b *DailyBudget) Observe(h http.Header) {
	rem, err := strconv.Atoi(h.Get("X-Ratelimit-Daily-Remaining"))
	if err != nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.remaining = rem
	if reset, err := strconv.ParseInt(h.Get("X-Ratelimit-Daily-Reset"), 10, 64); err == nil {
		b.resetAt = time.Unix(reset, 0)
	}
}

// BackgroundWait returns how long background work should wait before using
// more of the allowance: zero if there's enough left (or nothing is known yet),
// otherwise the time until the daily reset (at least a minute).
func (b *DailyBudget) BackgroundWait(now time.Time) time.Duration {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.reserve <= 0 || b.remaining < 0 || b.remaining >= b.reserve {
		return 0
	}
	if !b.resetAt.After(now) {
		// Past the reset, but no response has reported the new allowance yet.
		// Assume it reset; the next response will correct this.
		return 0
	}
	return max(time.Minute, b.resetAt.Sub(now)+time.Minute)
}

// Remaining returns the last reported remaining allowance, or -1 if unknown.
func (b *DailyBudget) Remaining() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.remaining
}

// BudgetTransport feeds every upstream response's rate-limit headers to a DailyBudget.
type BudgetTransport struct {
	Budget *DailyBudget
	http.RoundTripper
}

// RoundTrip passes the request through and records the response's budget headers.
func (t BudgetTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.RoundTripper.RoundTrip(r)
	if resp != nil {
		t.Budget.Observe(resp.Header)
		if resp.StatusCode == http.StatusTooManyRequests {
			t.Budget.observeRetryAfter(resp.Header, time.Now())
		}
	}
	return resp, err
}

// observeRetryAfter treats a 429 with a long Retry-After (more than 10 minutes)
// as the daily allowance being used up, in case the daily headers are missing.
func (b *DailyBudget) observeRetryAfter(h http.Header, now time.Time) {
	secs, err := strconv.Atoi(h.Get("Retry-After"))
	if err != nil || secs < 600 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.remaining = 0
	b.resetAt = now.Add(time.Duration(secs) * time.Second)
}
