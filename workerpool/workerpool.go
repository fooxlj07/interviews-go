package workerpool

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Job struct {
	ID int
}

type Result struct {
	JobID int
	Value string
}

func work(ctx context.Context, j Job) Result {
	select {
	case <-time.After(10 * time.Millisecond):
		return Result{JobID: j.ID, Value: fmt.Sprintf("done-%d", j.ID)}
	case <-ctx.Done():
		return Result{}
	}
}

// RunAll processes all jobs and returns the completed results.
// Refactor: replace one-goroutine-per-job with exactly numWorkers goroutines
// that each pull from a shared jobs channel (worker pool pattern).
// Workers should stop when the jobs channel is closed or ctx is cancelled.
func RunAll(ctx context.Context, jobs []Job, numWorkers int) []Result {
	var results []Result

	jobsChan := make(chan Job, numWorkers)
	resultsChan := make(chan Result, numWorkers)

	go func() {
		defer close(jobsChan)
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				return
			case jobsChan <- job:
			}
		}
	}()

	wg := sync.WaitGroup{}
	wg.Add(numWorkers)
	for range numWorkers {
		go func() {
			defer wg.Done()
			for job := range jobsChan {
				resultsChan <- work(ctx, job)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for r := range resultsChan {
		results = append(results, r)
	}
	return results
}
