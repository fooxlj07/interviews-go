package generics

// Number is a constraint that allows any integer or float type,
// including user-defined types with those underlying types (e.g. type Celsius float64).
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~float32 | ~float64
}

// Map applies f to each element and returns the results.
// Use two type parameters: one for input, one for output.
func Map[T, U any](slice []T, f func(T) U) []U {
	results := []U{}
	for _, t := range slice {
		results = append(results, f(t))
	}
	return results
}

// Filter returns elements for which pred returns true.
func Filter[T any](slice []T, pred func(T) bool) []T {
	results := []T{}
	for _, s := range slice {
		if pred(s) {
			results = append(results, s)
		}
	}
	return results
}

// Reduce folds slice into a single value, starting from init.
// Use two type parameters: one for the slice elements, one for the accumulator.
func Reduce[T, U any](slice []T, init U, f func(U, T) U) U {
	result := init
	for _, t := range slice {
		result = f(result, t)
	}
	return result
}

// Contains reports whether v is in slice.
// Requires T to be comparable (supports == and !=).
func Contains[T comparable](slice []T, v T) bool {
	for _, t := range slice {
		if t == v {
			return true
		}
	}
	return false
}

// Unique returns a new slice with duplicates removed, preserving order.
// Requires T to be comparable.
func Unique[T comparable](slice []T) []T {
	m := map[T]bool{}
	results := []T{}
	for _, t := range slice {
		if !m[t] {
			results = append(results, t)
			m[t] = true
		}
	}
	return results
}

// Keys returns all keys of a map in unspecified order.
func Keys[K comparable, V any](m map[K]V) []K {
	keys := []K{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Sum returns the sum of all elements.
// Use the Number constraint so it works for int, float64, and custom numeric types.
func Sum[T Number](slice []T) T {
	var result T
	for _, t := range slice {
		result += t
	}
	return result
}

// Stack is a generic LIFO data structure.
// Implement Push, Pop, Peek, Len.
// Pop and Peek return (T, bool) — false if the stack is empty.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var v T
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[T]) Peek() (T, bool) {
	var v T
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[0]
	return v, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}
