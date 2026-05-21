package main

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestRunWithCache_ReturnCorrectResult(t *testing.T) {
	cache := &sync.Map{}
	task := Task{ID: 1, Input: 5}
	result := runWithCache(cache, task)
	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.Value != 10 {
		t.Fatalf("got %d, want 10", result.Value)
	}
}

func TestRunWithCache_ComputesOnceOnCacheHit(t *testing.T) {
	cache := &sync.Map{}
	task := Task{ID: 1, Input: 5}
	r1 := runWithCache(cache, task)
	r2 := runWithCache(cache, task)
	if r1 != r2 {
		t.Fatal("cache hit should return same result")
	}
}

func TestRunWithCache_NegativeInput(t *testing.T) {
	cache := &sync.Map{}
	result := runWithCache(cache, Task{ID: 1, Input: -1})
	if result.Err == nil {
		t.Fatal("expected error for negative input")
	}
}

func TestRunAll_Success(t *testing.T) {
	tasks := []Task{{ID: 1, Input: 3}, {ID: 2, Input: 5}}
	results, err := runAll(tasks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
}

func TestRunAll_ErrorPropagates(t *testing.T) {
	tasks := []Task{{ID: 1, Input: 3}, {ID: 2, Input: -1}}
	_, err := runAll(tasks)
	if err == nil {
		t.Fatal("expected error when a task has negative input")
	}
}

func TestRunAll_DeduplicatesViaSingleflight(t *testing.T) {
	tasks := []Task{
		{ID: 1, Input: 4},
		{ID: 1, Input: 4},
		{ID: 1, Input: 4},
	}
	results, err := runAll(tasks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range results {
		if r.Value != 8 {
			t.Fatalf("got %d, want 8", r.Value)
		}
	}
}

func TestRunWithDeadline_Success(t *testing.T) {
	result, err := runWithDeadline(context.Background(), Task{ID: 1, Input: 5}, 1*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Value != 10 {
		t.Fatalf("got %d, want 10", result.Value)
	}
}

func TestRunWithDeadline_Timeout(t *testing.T) {
	_, err := runWithDeadline(context.Background(), Task{ID: 1, Input: 5}, 1*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestRunWithDeadline_ParentCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := runWithDeadline(ctx, Task{ID: 1, Input: 5}, 1*time.Second)
	if err == nil {
		t.Fatal("expected error when parent context is already cancelled")
	}
}
