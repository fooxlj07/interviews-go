package goroutine1

import "time"

func process(n int) int {
	time.Sleep(10 * time.Millisecond)
	return n * 2
}

// Run calls process(n) and returns the result.
// Refactor: run process in a goroutine and get the result back via a channel.
func Run(n int) int {
	resultCh := make(chan int)
	go func() {
		resultCh <- process(n)
	}()

	return <-resultCh
}
