package fanout

import (
	"context"
	"fmt"
	"time"
)

type Result struct {
	ID    int
	Value string
	Err   error
}

func fetch(ctx context.Context, id int) Result {
	time.Sleep(10 * time.Millisecond)
	if id < 0 {
		return Result{ID: id, Err: fmt.Errorf("invalid id: %d", id)}
	}
	return Result{ID: id, Value: fmt.Sprintf("data-%d", id)}
}

func FetchAll(ctx context.Context, ids []int) []Result {
	type item struct {
		i int
		r Result
	}
	results := make([]Result, len(ids))
	resultsChan := make(chan item, len(ids))

	for i, id := range ids {
		go func() {
			r := fetch(ctx, id)
			resultsChan <- item{i, r}
		}()
	}

	for i := 0; i < len(ids); i++ {
		select {
		case <-ctx.Done():
			return results
		case item := <-resultsChan:
			results[item.i] = item.r
		}
	}
	return results
}
