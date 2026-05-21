package main

import (
	"fmt"
	"time"
)

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID  int
	Output string
	Err    error
}

func process(job Job) Result {
	if job.Payload == "" {
		return Result{JobID: job.ID, Err: fmt.Errorf("empty payload")}
	}
	return Result{JobID: job.ID, Output: "processed: " + job.Payload}
}

func runWorkerPool(jobs []Job, numWorkers int) []Result {
	jobCh := make(chan Job, numWorkers)
	resultCh := make(chan Result, numWorkers)

	for range numWorkers {
		go func() {
			for job := range jobCh {
				resultCh <- process(job)
			}
		}()
	}

	go func() {
		for _, job := range jobs {
			jobCh <- job
		}
		close(jobCh)
	}()

	var results []Result
	for range jobs {
		results = append(results, <-resultCh)
	}

	return results
}

func runWithTimeout(job Job, timeout time.Duration) Result {
	ch := make(chan Result, 1)
	go func() {
		ch <- process(job)
	}()

	select {
	case result := <-ch:
		return result
	case <-time.After(timeout):
		return Result{JobID: job.ID, Err: fmt.Errorf("timeout")}
	}
}
