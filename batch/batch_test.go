package batch

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestProcessAll(t *testing.T) {
	tasks := []Task{{1}, {2}, {3}, {4}, {5}}
	outputs := ProcessAll(context.Background(), tasks, 2)
	assert.Len(t, outputs, 5)
	for _, o := range outputs {
		assert.NotEmpty(t, o.Data)
	}
}

func TestProcessAll_Empty(t *testing.T) {
	outputs := ProcessAll(context.Background(), nil, 2)
	assert.Empty(t, outputs)
}

func TestProcessAll_LimitsWorkers(t *testing.T) {
	// 20 tasks, numWorkers=2, each takes 10ms
	// worker pool:  ~100ms (10 rounds of 2 workers)
	// sequential:   ~200ms (one at a time)
	// one-per-task: ~10ms  (all in parallel)
	start := time.Now()
	ProcessAll(context.Background(), make([]Task, 20), 2)
	elapsed := time.Since(start)
	assert.Greater(t, elapsed, 80*time.Millisecond, "should not run all tasks in parallel")
	assert.Less(t, elapsed, 150*time.Millisecond, "should not run sequentially")
}

func TestProcessAll_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	start := time.Now()
	ProcessAll(ctx, make([]Task, 20), 2)
	assert.Less(t, time.Since(start), 100*time.Millisecond, "should stop early on cancellation")
}
