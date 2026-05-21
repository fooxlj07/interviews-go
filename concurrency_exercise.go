package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type Task struct {
	ID    int
	Input int
}

type TaskResult struct {
	TaskID int
	Value  int
	Err    error
}

func compute(task Task) TaskResult {
	time.Sleep(50 * time.Millisecond)
	if task.Input < 0 {
		return TaskResult{TaskID: task.ID, Err: errors.New("negative input")}
	}
	return TaskResult{TaskID: task.ID, Value: task.Input * 2}
}

func runWithCache(cache *sync.Map, task Task) TaskResult {
	if v, ok := cache.Load(task.ID); ok {
		return v.(TaskResult)
	}
	res := compute(task)
	cache.Store(task.ID, res)
	return res
}

func runWithCacheV2(cache *sync.Map, g *singleflight.Group, task Task) TaskResult {
	v, _, _ := g.Do(fmt.Sprintf("%d", task.ID), func() (any, error) {
		if v, ok := cache.Load(task.ID); ok {
			return v, nil
		}
		result := compute(task)
		cache.Store(task.ID, result)
		return result, nil
	})
	return v.(TaskResult)
}

func runAll(tasks []Task) ([]TaskResult, error) {
	cache := &sync.Map{}
	results := make([]TaskResult, len(tasks))
	g := new(singleflight.Group)
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func(i int, task Task) {
			results[i] = runWithCacheV2(cache, g, task)
			wg.Done()
		}(i, task)
	}
	wg.Wait()

	for _, r := range results {
		if r.Err != nil {
			return nil, fmt.Errorf("task %d failed: %w", r.TaskID, r.Err)
		}
	}
	return results, nil
}

func runWithDeadline(ctx context.Context, task Task, deadline time.Duration) (TaskResult, error) {
	newCtx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	ch := make(chan TaskResult, 1)
	go func() {
		ch <- compute(task)
	}()

	select {
	case <-newCtx.Done():
		return TaskResult{}, fmt.Errorf("task %v error out", newCtx.Err())
	case r := <-ch:
		return r, nil
	}
}
