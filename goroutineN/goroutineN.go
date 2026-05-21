package goroutineN

import "time"

func process(n int) int {
	time.Sleep(10 * time.Millisecond)
	return n * 2
}

// RunAll calls process for each n and returns all results.
// Refactor: run each process in a goroutine and collect all results.
func RunAll(nums []int) []int {
	results := make([]int, len(nums))
	resultsChan := make(chan int, len(nums))

	for _, n := range nums {
		go func() {
			resultsChan <- process(n)
		}()
	}

	for i := 0; i < len(nums); i++ {
		r := <-resultsChan
		results[i] = r
	}

	return results
}
