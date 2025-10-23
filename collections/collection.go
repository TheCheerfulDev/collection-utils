package collections

import "github.com/thecheerfuldev/collection-utils/compare"

type collection[T any] interface {
	Add(value T)
	Remove(value T)
	Contains(value T) bool
	List() []T
	Size() int
	Equals(other collection[T]) bool
}

// SET IMPLEMENTATION

type Set[T comparable] struct {
	elements map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{elements: make(map[T]struct{})}
}

func (s Set[T]) Add(value T) {
	s.elements[value] = struct{}{}
}

func (s Set[T]) Remove(value T) {
	delete(s.elements, value)
}

func (s Set[T]) Contains(value T) bool {
	_, found := s.elements[value]
	return found
}

func (s Set[T]) List() []T {
	keys := make([]T, 0, len(s.elements))
	for k := range s.elements {
		keys = append(keys, k)
	}
	return keys
}

func (s Set[T]) Size() int {
	return len(s.elements)
}

func (s Set[T]) Equals(other collection[T]) bool {
	return compare.EqualArraysIgnoringOrder(s.List(), other.List())
}

// LIST IMPLEMENTATION

type List[T any] struct {
	elements []T
}

func NewList[T any]() *List[T] {
	return &List[T]{elements: make([]T, 0)}
}

func (l *List[T]) Add(value T) {
	l.elements = append(l.elements, value)
}

func (l *List[T]) Remove(value T) {
	// implement
}

// GENERIC

func Equals[T comparable](a, b collection[T]) bool {
	return a.Equals(b)
}
