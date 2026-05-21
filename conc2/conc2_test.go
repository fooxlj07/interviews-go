package conc2

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSemaphore_Correctness(t *testing.T) {
	results := RunWithSemaphore(context.Background(), []Job{{1}, {2}, {3}, {4}, {5}}, 2)
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestSemaphore_LimitsConcurrency(t *testing.T) {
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

func TestPool_Correctness(t *testing.T) {
	results := RunWithPool(context.Background(), []Job{{1}, {2}, {3}, {4}, {5}}, 2)
	assert.Len(t, results, 5)
	for _, r := range results {
		assert.NotEmpty(t, r.Value)
	}
}

func TestPool_LimitsConcurrency(t *testing.T) {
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
