package conc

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
		return Result{JobID: j.ID, Value: fmt.Sprintf("result-%d", j.ID)}
	case <-ctx.Done():
		return Result{}
	}
}

// RunWithSemaphore processes all jobs with at most maxWorkers running concurrently.
// Use a buffered channel as a semaphore (one goroutine per job, limited by token bucket).
func RunWithSemaphore(ctx context.Context, jobs []Job, maxWorkers int) []Result {
	results := []Result{}
	sema := make(chan struct{}, maxWorkers)
	resultsChan := make(chan Result, maxWorkers)

	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			case sema <- struct{}{}:
				defer func() { <-sema }()
				resultsChan <- work(ctx, job)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for result := range resultsChan {
		results = append(results, result)
	}
	return results
}

// RunWithPool processes all jobs using exactly numWorkers long-lived goroutines.
// Use a jobs channel fed by a sender goroutine and drained by numWorkers workers.
func RunWithPool(ctx context.Context, jobs []Job, numWorkers int) []Result {
	jobsChan := make(chan Job, numWorkers)
	resultsChan := make(chan Result, numWorkers)
	results := []Result{}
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

	var wg sync.WaitGroup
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

	for result := range resultsChan {
		results = append(results, result)
	}
	return results
}
