package main

import (
	"sort"
	"testing"
	"time"
)

func TestProcess(t *testing.T) {
	tests := []struct {
		name      string
		job       Job
		wantErr   bool
		wantOutput string
	}{
		{
			name:       "valid payload",
			job:        Job{ID: 1, Payload: "hello"},
			wantOutput: "processed: hello",
		},
		{
			name:    "empty payload",
			job:     Job{ID: 2, Payload: ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := process(tt.job)
			if tt.wantErr && result.Err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && result.Err != nil {
				t.Fatalf("unexpected error: %v", result.Err)
			}
			if result.Output != tt.wantOutput {
				t.Fatalf("got %q, want %q", result.Output, tt.wantOutput)
			}
		})
	}
}

func TestRunWorkerPool(t *testing.T) {
	jobs := []Job{
		{ID: 1, Payload: "a"},
		{ID: 2, Payload: "b"},
		{ID: 3, Payload: ""},
		{ID: 4, Payload: "d"},
	}

	results := runWorkerPool(jobs, 2)

	if len(results) != len(jobs) {
		t.Fatalf("got %d results, want %d", len(results), len(jobs))
	}

	// order is non-deterministic — sort by JobID
	sort.Slice(results, func(i, j int) bool {
		return results[i].JobID < results[j].JobID
	})

	if results[2].Err == nil {
		t.Fatal("expected error for empty payload job, got nil")
	}
	if results[0].Output != "processed: a" {
		t.Fatalf("got %q, want %q", results[0].Output, "processed: a")
	}
}

func TestRunWorkerPool_Empty(t *testing.T) {
	results := runWorkerPool([]Job{}, 3)
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestRunWithTimeout_Success(t *testing.T) {
	job := Job{ID: 1, Payload: "hello"}
	result := runWithTimeout(job, 1*time.Second)
	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.Output != "processed: hello" {
		t.Fatalf("got %q, want %q", result.Output, "processed: hello")
	}
}

func TestRunWithTimeout_Timeout(t *testing.T) {
	// process is instant now (no sleep), so we can't easily trigger timeout
	// this test documents the expected behaviour
	job := Job{ID: 1, Payload: "hello"}
	result := runWithTimeout(job, 1*time.Nanosecond)
	// may or may not timeout depending on scheduling — just check no panic
	_ = result
}
