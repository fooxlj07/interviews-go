package goroutine1

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	assert.Equal(t, 10, Run(5))
}

func TestRun_IsConcurrent(t *testing.T) {
	start := time.Now()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); Run(5) }()
	go func() { defer wg.Done(); Run(5) }()
	wg.Wait()
	assert.Less(t, time.Since(start), 15*time.Millisecond, "two calls should run in ~10ms concurrently, not ~20ms sequentially")
}
