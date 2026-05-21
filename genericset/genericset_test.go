package genericset

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	s := New[int]()
	assert.Equal(t, 0, s.Len())
}

func TestAdd(t *testing.T) {
	s := New[int]()
	s.Add(1)
	s.Add(2)
	s.Add(2) // duplicate
	assert.Equal(t, 2, s.Len())
	assert.True(t, s.Contains(1))
	assert.True(t, s.Contains(2))
}

func TestRemove(t *testing.T) {
	s := New[string]()
	s.Add("a")
	s.Add("b")
	s.Remove("a")
	s.Remove("x") // no-op
	assert.Equal(t, 1, s.Len())
	assert.False(t, s.Contains("a"))
}

func TestContains(t *testing.T) {
	s := New[int]()
	s.Add(42)
	assert.True(t, s.Contains(42))
	assert.False(t, s.Contains(99))
}

func TestSlice(t *testing.T) {
	s := New[int]()
	s.Add(1)
	s.Add(2)
	s.Add(3)
	assert.ElementsMatch(t, []int{1, 2, 3}, s.Slice())
}

func TestUnion(t *testing.T) {
	a := New[int]()
	a.Add(1)
	a.Add(2)
	b := New[int]()
	b.Add(2)
	b.Add(3)
	u := Union(a, b)
	assert.Equal(t, 3, u.Len())
	assert.True(t, u.Contains(1))
	assert.True(t, u.Contains(2))
	assert.True(t, u.Contains(3))
}

func TestIntersection(t *testing.T) {
	a := New[int]()
	a.Add(1)
	a.Add(2)
	b := New[int]()
	b.Add(2)
	b.Add(3)
	i := Intersection(a, b)
	assert.Equal(t, 1, i.Len())
	assert.True(t, i.Contains(2))
}

func TestDifference(t *testing.T) {
	a := New[int]()
	a.Add(1)
	a.Add(2)
	b := New[int]()
	b.Add(2)
	b.Add(3)
	d := Difference(a, b)
	assert.Equal(t, 1, d.Len())
	assert.True(t, d.Contains(1))
	assert.False(t, d.Contains(2))
}

func TestStrings(t *testing.T) {
	s := New[string]()
	s.Add("go")
	s.Add("generics")
	assert.True(t, s.Contains("go"))
	assert.False(t, s.Contains("rust"))
}
