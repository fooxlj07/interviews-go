package semaphore

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Result struct {
	ID    int
	Value string
}

func process(id int) Result {
	time.Sleep(10 * time.Millisecond)
	return Result{ID: id, Value: fmt.Sprintf("result-%d", id)}
}

// RunAll runs process for each id concurrently with no limit on concurrency.
// Refactor: limit concurrency to maxWorkers using a buffered channel as a semaphore.
func RunAll(ctx context.Context, ids []int, maxWorkers int) []Result {
	results := make([]Result, len(ids))

	sema := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	for i, id := range ids {
		select {
		case <-ctx.Done():
			wg.Wait()
			return results
		case sema <- struct{}{}:
		}
		wg.Add(1)
		go func(i, id int) {
			defer wg.Done()
			defer func() { <-sema }()
			results[i] = process(id)
		}(i, id)
	}
	wg.Wait()
	return results
}
