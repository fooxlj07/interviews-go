package workerpool

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRunAll(t *testing.T) {
	jobs := []Job{{1}, {2}, {3}, {4}, {5}}
	results := RunAll(context.Background(), jobs, 2)
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestRunAll_Empty(t *testing.T) {
	results := RunAll(context.Background(), nil, 2)
	assert.Empty(t, results)
}

func TestRunAll_LimitsWorkers(t *testing.T) {
	// 20 jobs, numWorkers=2, each takes 10ms
	// worker pool:  ~100ms (10 rounds of 2 workers)
	// one-per-job: ~10ms  (all 20 goroutines in parallel)
	start := time.Now()
	RunAll(context.Background(), make([]Job, 20), 2)
	assert.Greater(t, time.Since(start), 80*time.Millisecond, "should run at most numWorkers jobs concurrently")
}

func TestRunAll_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	start := time.Now()
	RunAll(ctx, make([]Job, 20), 2)
	assert.Less(t, time.Since(start), 100*time.Millisecond, "should stop early on context cancellation")
}
