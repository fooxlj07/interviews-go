package semaphore

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRunAll(t *testing.T) {
	results := RunAll(context.Background(), []int{1, 2, 3, 4, 5}, 2)
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestRunAll_Empty(t *testing.T) {
	results := RunAll(context.Background(), []int{}, 2)
	assert.Empty(t, results)
}

func TestRunAll_LimitsConccurency(t *testing.T) {
	// 10 ids, maxWorkers=2, each takes 10ms
	// with limit: ~50ms (5 rounds of 2)
	// without limit: ~10ms (all parallel)
	start := time.Now()
	RunAll(context.Background(), make([]int, 10), 2)
	assert.Greater(t, time.Since(start), 40*time.Millisecond, "should be throttled by maxWorkers")
}

func TestRunAll_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	start := time.Now()
	RunAll(ctx, make([]int, 20), 2)
	assert.Less(t, time.Since(start), 100*time.Millisecond, "should stop early on cancellation")
}
