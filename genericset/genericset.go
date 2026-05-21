package genericset

// Set is a generic unordered collection of unique elements.
// T must be comparable so elements can be checked for equality.
type Set[T comparable] struct {
	items map[T]struct{}
}

// New returns an empty Set.
func New[T comparable]() Set[T] {
	return Set[T]{
		items: map[T]struct{}{},
	}
}

// Add inserts v into the set. No-op if already present.
func (s *Set[T]) Add(v T) {
	s.items[v] = struct{}{}
}

// Remove deletes v from the set. No-op if not present.
func (s *Set[T]) Remove(v T) {
	delete(s.items, v)
}

// Contains reports whether v is in the set.
func (s Set[T]) Contains(v T) bool {
	_, ok := s.items[v]
	return ok
}

// Len returns the number of elements.
func (s Set[T]) Len() int {
	return len(s.items)
}

// Slice returns the elements as a slice in unspecified order.
func (s Set[T]) Slice() []T {
	results := []T{}
	for k := range s.items {
		results = append(results, k)
	}
	return results
}

// Union returns a new set with all elements from both sets.
func Union[T comparable](a, b Set[T]) Set[T] {
	c := New[T]()

	for k := range a.items {
		c.Add(k)
	}
	for k := range b.items {
		c.Add(k)
	}
	return c
}

// Intersection returns a new set with only elements present in both sets.
func Intersection[T comparable](a, b Set[T]) Set[T] {
	c := New[T]()

	for k := range a.items {
		if b.Contains(k) {
			c.Add(k)
		}
	}
	return c
}

// Difference returns a new set with elements in a that are not in b.
func Difference[T comparable](a, b Set[T]) Set[T] {
	c := New[T]()

	for k := range a.items {
		if !b.Contains(k) {
			c.Add(k)
		}
	}
	return c
}
