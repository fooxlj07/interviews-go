package goroutineCtx

import (
	"context"
	"time"
)

func process(n int) int {
	time.Sleep(10 * time.Millisecond)
	return n * 2
}

// RunAll calls process for each n concurrently and returns all results.
// Refactor: stop early and return partial results when ctx is cancelled.
func RunAll(ctx context.Context, nums []int) []int {
	type item struct {
		i int
		v int
	}
	results := make([]int, len(nums))
	resultsChan := make(chan item, len(nums))
	for i, n := range nums {
		go func() {
			r := process(n)
			resultsChan <- item{i, r}
		}()
	}
	for i := 0; i < len(nums)-1; i++ {
		select {
		case <-ctx.Done():
			return results
		case item := <-resultsChan:
			results[item.i] = item.v
		}
	}

	return results
}
