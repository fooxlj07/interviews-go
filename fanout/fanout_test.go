package fanout

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFetchAll_AllValid(t *testing.T) {
	results := FetchAll(context.Background(), []int{1, 2, 3})
	assert.Len(t, results, 3)
	for _, r := range results {
		assert.NoError(t, r.Err)
		assert.NotEmpty(t, r.Value)
	}
}

func TestFetchAll_InvalidID(t *testing.T) {
	results := FetchAll(context.Background(), []int{1, -1, 3})
	assert.Len(t, results, 3)

	var errCount int
	for _, r := range results {
		if r.Err != nil {
			errCount++
		}
	}
	assert.Equal(t, 1, errCount)
}

func TestFetchAll_Empty(t *testing.T) {
	results := FetchAll(context.Background(), []int{})
	assert.Empty(t, results)
}

func TestFetchAll_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()

	start := time.Now()
	FetchAll(ctx, []int{1, 2, 3, 4, 5})
	elapsed := time.Since(start)

	assert.Less(t, elapsed, 30*time.Millisecond, "should stop early on cancellation")
}
