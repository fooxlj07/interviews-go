package conc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// --- semaphore tests ---

func TestSemaphore_Correctness(t *testing.T) {
	jobs := []Job{{1}, {2}, {3}, {4}, {5}}
	results := RunWithSemaphore(context.Background(), jobs, 2)
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestSemaphore_LimitsConcurrency(t *testing.T) {
	// 20 jobs, maxWorkers=2, each 10ms → ~100ms total
	start := time.Now()
	RunWithSemaphore(context.Background(), make([]Job, 20), 2)
	assert.Greater(t, time.Since(start), 80*time.Millisecond)
}

func TestSemaphore_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	start := time.Now()
	RunWithSemaphore(ctx, make([]Job, 20), 2)
	assert.Less(t, time.Since(start), 100*time.Millisecond)
}

// --- worker pool tests ---

func TestPool_Correctness(t *testing.T) {
	jobs := []Job{{1}, {2}, {3}, {4}, {5}}
	results := RunWithPool(context.Background(), jobs, 2)
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestPool_LimitsConcurrency(t *testing.T) {
	// 20 jobs, numWorkers=2, each 10ms → ~100ms total
	start := time.Now()
	RunWithPool(context.Background(), make([]Job, 20), 2)
	assert.Greater(t, time.Since(start), 80*time.Millisecond)
}

func TestPool_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	start := time.Now()
	RunWithPool(ctx, make([]Job, 20), 2)
	assert.Less(t, time.Since(start), 100*time.Millisecond)
}
