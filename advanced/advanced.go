package advanced

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Item struct {
	ID int
}

type Result struct {
	ItemID int
	Value  string
}

func process(ctx context.Context, item Item) Result {
	select {
	case <-time.After(10 * time.Millisecond):
		return Result{ItemID: item.ID, Value: fmt.Sprintf("processed-%d", item.ID)}
	case <-ctx.Done():
		return Result{}
	}
}

// source emits all items into a returned channel, then closes it.
// Must stop and close early if ctx is cancelled.
func source(ctx context.Context, items []Item) <-chan Item {
	ch := make(chan Item)
	go func() {
		defer close(ch)
		for _, item := range items {
			select {
			case <-ctx.Done():
				return
			case ch <- item:
			}
		}
	}()
	return ch
}

// fanout reads from in using exactly numWorkers long-lived goroutines (worker pool).
// Returns a channel of results, closed when all workers finish.
func fanout(ctx context.Context, in <-chan Item, numWorkers int) <-chan Result {
	outputChan := make(chan Result, numWorkers)

	var wg sync.WaitGroup
	wg.Add(numWorkers)
	for range numWorkers {
		go func() {
			defer wg.Done()
			for item := range in {
				outputChan <- process(ctx, item)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(outputChan)
	}()
	return outputChan
}

// throttle reads from in, spawning one goroutine per item but limiting
// concurrent calls to process() to maxConcurrent using a semaphore.
// Returns a channel of results, closed when all goroutines finish.
func throttle(ctx context.Context, in <-chan Item, maxConcurrent int) <-chan Result {
	resultsChan := make(chan Result, maxConcurrent)
	sema := make(chan struct{}, maxConcurrent)

	var wg sync.WaitGroup
	go func() {
		for item := range in {
			wg.Add(1)
			sema <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sema }()
				resultsChan <- process(ctx, item)
			}()
		}
		wg.Wait()
		close(resultsChan)
	}()
	return resultsChan
}

// ProcessWithPool wires: source → fanout → collect results
func ProcessWithPool(ctx context.Context, items []Item, numWorkers int) []Result {
	in := source(ctx, items)
	resultsChan := fanout(ctx, in, numWorkers)
	results := []Result{}

	for r := range resultsChan {
		results = append(results, r)
	}
	return results
}

// ProcessWithThrottle wires: source → throttle → collect results
func ProcessWithThrottle(ctx context.Context, items []Item, maxConcurrent int) []Result {
	in := source(ctx, items)
	resultsChan := throttle(ctx, in, maxConcurrent)
	results := []Result{}

	for r := range resultsChan {
		results = append(results, r)
	}
	return results
}
