package internal

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDailyBudget(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	b := NewDailyBudget(1500)

	assert.Zero(t, b.BackgroundWait(now), "nothing reported yet: don't block")

	h := http.Header{}
	h.Set("X-Ratelimit-Daily-Remaining", "3117")
	h.Set("X-Ratelimit-Daily-Reset", strconv.FormatInt(now.Add(2*time.Hour).Unix(), 10))
	b.Observe(h)
	assert.Zero(t, b.BackgroundWait(now), "plenty left")

	h.Set("X-Ratelimit-Daily-Remaining", "1499")
	b.Observe(h)
	wait := b.BackgroundWait(now)
	assert.GreaterOrEqual(t, wait, 2*time.Hour, "below reserve: wait for the reset")
	assert.Less(t, wait, 2*time.Hour+2*time.Minute)

	assert.Zero(t, b.BackgroundWait(now.Add(3*time.Hour)), "after the reset: carry on")

	var nilBudget *DailyBudget
	assert.Zero(t, nilBudget.BackgroundWait(now), "nil budget never blocks")
	assert.Zero(t, NewDailyBudget(0).BackgroundWait(now), "reserve 0 never blocks")
}

func TestDailyBudgetRetryAfter(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	b := NewDailyBudget(1500)

	h := http.Header{}
	h.Set("Retry-After", "30") // per-minute limit: not the daily allowance
	b.observeRetryAfter(h, now)
	assert.Zero(t, b.BackgroundWait(now))

	h.Set("Retry-After", "70129") // daily allowance used up
	b.observeRetryAfter(h, now)
	assert.Equal(t, 0, b.Remaining())
	assert.Greater(t, b.BackgroundWait(now), 19*time.Hour)
}
