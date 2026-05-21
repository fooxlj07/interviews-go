package goroutineN

import (
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRunAll(t *testing.T) {
	result := RunAll([]int{1, 2, 3, 4, 5})
	sort.Ints(result)
	assert.Equal(t, []int{2, 4, 6, 8, 10}, result)
}

func TestRunAll_IsConcurrent(t *testing.T) {
	start := time.Now()
	RunAll([]int{1, 2, 3, 4, 5})
	assert.Less(t, time.Since(start), 50*time.Millisecond, "5 tasks x 10ms should run concurrently, not sequentially")
}

func TestRunAll_Empty(t *testing.T) {
	assert.Empty(t, RunAll([]int{}))
}
