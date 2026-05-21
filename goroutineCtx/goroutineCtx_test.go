package goroutineCtx

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRunAll(t *testing.T) {
	result := RunAll(context.Background(), []int{1, 2, 3})
	assert.Len(t, result, 3)
}

func TestRunAll_CancelStopsEarly(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()

	start := time.Now()
	RunAll(ctx, []int{1, 2, 3, 4, 5})
	assert.Less(t, time.Since(start), 30*time.Millisecond, "should stop early on cancellation")
}
