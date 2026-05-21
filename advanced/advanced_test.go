package advanced

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// --- source ---

func TestSource_EmitsAll(t *testing.T) {
	items := []Item{{1}, {2}, {3}}
	ch := source(context.Background(), items)
	var got []Item
	for item := range ch {
		got = append(got, item)
	}
	assert.Len(t, got, 3)
}

func TestSource_ClosesOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately
	ch := source(ctx, make([]Item, 20))
	var count int
	for range ch {
		count++
	}
	assert.Less(t, count, 20, "should stop early on cancellation")
}

// --- fanout ---

func TestFanout_Correctness(t *testing.T) {
	items := []Item{{1}, {2}, {3}, {4}, {5}}
	ch := source(context.Background(), items)
	results := collect(fanout(context.Background(), ch, 2))
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestFanout_LimitsWorkers(t *testing.T) {
	ch := source(context.Background(), make([]Item, 20))
	start := time.Now()
	collect(fanout(context.Background(), ch, 2))
	assert.Greater(t, time.Since(start), 80*time.Millisecond)
}

func TestFanout_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	ch := source(ctx, make([]Item, 20))
	start := time.Now()
	collect(fanout(ctx, ch, 2))
	assert.Less(t, time.Since(start), 100*time.Millisecond)
}

// --- throttle ---

func TestThrottle_Correctness(t *testing.T) {
	items := []Item{{1}, {2}, {3}, {4}, {5}}
	ch := source(context.Background(), items)
	results := collect(throttle(context.Background(), ch, 2))
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestThrottle_LimitsConcurrency(t *testing.T) {
	ch := source(context.Background(), make([]Item, 20))
	start := time.Now()
	collect(throttle(context.Background(), ch, 2))
	assert.Greater(t, time.Since(start), 80*time.Millisecond)
}

func TestThrottle_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	ch := source(ctx, make([]Item, 20))
	start := time.Now()
	collect(throttle(ctx, ch, 2))
	assert.Less(t, time.Since(start), 100*time.Millisecond)
}

// --- end-to-end ---

func TestProcessWithPool(t *testing.T) {
	results := ProcessWithPool(context.Background(), make([]Item, 10), 2)
	assert.Len(t, results, 10)
}

func TestProcessWithThrottle(t *testing.T) {
	results := ProcessWithThrottle(context.Background(), make([]Item, 10), 2)
	assert.Len(t, results, 10)
}

// collect drains a result channel into a slice.
func collect(ch <-chan Result) []Result {
	var results []Result
	for r := range ch {
		results = append(results, r)
	}
	return results
}
