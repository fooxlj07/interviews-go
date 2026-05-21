package generics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// --- Map ---

func TestMap_Double(t *testing.T) {
	result := Map([]int{1, 2, 3}, func(v int) int { return v * 2 })
	assert.Equal(t, []int{2, 4, 6}, result)
}

func TestMap_ToString(t *testing.T) {
	result := Map([]int{1, 2, 3}, func(v int) string { return "x" })
	assert.Equal(t, []string{"x", "x", "x"}, result)
}

// --- Filter ---

func TestFilter_Even(t *testing.T) {
	result := Filter([]int{1, 2, 3, 4, 5}, func(v int) bool { return v%2 == 0 })
	assert.Equal(t, []int{2, 4}, result)
}

func TestFilter_Empty(t *testing.T) {
	result := Filter([]int{1, 3, 5}, func(v int) bool { return v%2 == 0 })
	assert.Empty(t, result)
}

// --- Reduce ---

func TestReduce_Sum(t *testing.T) {
	result := Reduce([]int{1, 2, 3, 4}, 0, func(acc, v int) int { return acc + v })
	assert.Equal(t, 10, result)
}

func TestReduce_ToString(t *testing.T) {
	result := Reduce([]string{"a", "b", "c"}, "", func(acc, v string) string { return acc + v })
	assert.Equal(t, "abc", result)
}

// --- Contains ---

func TestContains_Found(t *testing.T) {
	assert.True(t, Contains([]int{1, 2, 3}, 2))
}

func TestContains_NotFound(t *testing.T) {
	assert.False(t, Contains([]string{"a", "b"}, "c"))
}

// --- Unique ---

func TestUnique_Ints(t *testing.T) {
	result := Unique([]int{1, 2, 2, 3, 1})
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestUnique_Strings(t *testing.T) {
	result := Unique([]string{"a", "b", "a"})
	assert.Equal(t, []string{"a", "b"}, result)
}

// --- Keys ---

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	keys := Keys(m)
	assert.ElementsMatch(t, []string{"a", "b"}, keys)
}

// --- Sum ---

func TestSum_Ints(t *testing.T) {
	assert.Equal(t, 6, Sum([]int{1, 2, 3}))
}

func TestSum_Floats(t *testing.T) {
	assert.InDelta(t, 6.6, Sum([]float64{1.1, 2.2, 3.3}), 0.001)
}

type Celsius float64

func TestSum_CustomType(t *testing.T) {
	assert.Equal(t, Celsius(6.0), Sum([]Celsius{1.0, 2.0, 3.0}))
}

// --- Stack ---

func TestStack_PushPop(t *testing.T) {
	var s Stack[int]
	s.Push(1)
	s.Push(2)
	v, ok := s.Pop()
	assert.True(t, ok)
	assert.Equal(t, 2, v)
	assert.Equal(t, 1, s.Len())
}

func TestStack_PopEmpty(t *testing.T) {
	var s Stack[string]
	_, ok := s.Pop()
	assert.False(t, ok)
}

func TestStack_Peek(t *testing.T) {
	var s Stack[int]
	s.Push(42)
	v, ok := s.Peek()
	assert.True(t, ok)
	assert.Equal(t, 42, v)
	assert.Equal(t, 1, s.Len()) // peek doesn't remove
}
