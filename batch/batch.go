package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Task struct {
	ID int
}

type Output struct {
	TaskID int
	Data   string
}

func process(ctx context.Context, t Task) Output {
	select {
	case <-time.After(10 * time.Millisecond):
		return Output{TaskID: t.ID, Data: fmt.Sprintf("output-%d", t.ID)}
	case <-ctx.Done():
		return Output{}
	}
}

// ProcessAll runs process on every task and returns all outputs.
// Refactor: implement a worker pool with exactly numWorkers goroutines.
func ProcessAll(ctx context.Context, tasks []Task, numWorkers int) []Output {
	var outputs []Output
	var wg sync.WaitGroup
	tasksChan := make(chan Task, numWorkers)
	outputsChan := make(chan Output, numWorkers)

	go func() {
		defer close(tasksChan)
		for _, t := range tasks {
			select {
			case <-ctx.Done():
				return
			case tasksChan <- t:
			}
		}
	}()

	wg.Add(numWorkers)
	for range numWorkers {
		go func() {
			defer wg.Done()
			for task := range tasksChan {
				outputsChan <- process(ctx, task)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(outputsChan)
	}()

	for output := range outputsChan {
		outputs = append(outputs, output)
	}
	return outputs
}
