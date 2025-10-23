package compare

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEqualArrays_equal(t *testing.T) {
	inputA := []int{1, 2, 3, 4, 5}
	inputB := []int{1, 2, 3, 4, 5}

	assert.True(t, EqualArrays(inputA, inputB), "Arrays should be equal")
}

func TestEqualArrays_notEqual(t *testing.T) {
	inputA := []int{1, 2, 3, 4, 5}
	inputB := []int{1, 2, 3, 4, 6}

	assert.False(t, EqualArrays(inputA, inputB), "Arrays should not be equal")
}

func TestEqualArrays_differentLengths(t *testing.T) {
	inputA := []int{1, 2, 3}
	inputB := []int{1, 2, 3, 4}

	assert.False(t, EqualArrays(inputA, inputB), "Arrays with different lengths should not be equal")
}

func TestEqualArrays_withDuplicates(t *testing.T) {
	inputA := []int{1, 2, 2, 3}
	inputB := []int{1, 2, 2, 3}

	assert.True(t, EqualArrays(inputA, inputB), "Arrays with duplicates should be equal")
}

func TestEqualArrays_withDifferentDuplicates(t *testing.T) {
	inputA := []int{1, 2, 2, 3}
	inputB := []int{1, 2, 3, 3}

	assert.False(t, EqualArrays(inputA, inputB), "Arrays with different duplicates should not be equal")
}

func TestEqualArraysIgnoringOrder_equal(t *testing.T) {
	inputA := []int{1, 2, 3, 4, 5}
	inputB := []int{5, 4, 3, 2, 1}

	assert.True(t, EqualArraysIgnoringOrder(inputA, inputB), "Arrays should be equal ignoring order")
}

func TestEqualArraysIgnoringOrder_notEqual(t *testing.T) {
	inputA := []int{1, 2, 3, 4, 5}
	inputB := []int{1, 2, 3, 4, 6}

	assert.False(t, EqualArraysIgnoringOrder(inputA, inputB), "Arrays should not be equal ignoring order")
}

func TestEqualArraysIgnoringOrder_differentLengths(t *testing.T) {
	inputA := []int{1, 2, 3}
	inputB := []int{1, 2, 3, 4}

	assert.False(t, EqualArraysIgnoringOrder(inputA, inputB), "Arrays with different lengths should not be equal ignoring order")
}

func TestEqualArraysIgnoringOrder_withDuplicates(t *testing.T) {
	inputA := []int{1, 2, 2, 3}
	inputB := []int{2, 1, 3, 2}

	assert.True(t, EqualArraysIgnoringOrder(inputA, inputB), "Arrays with duplicates should be equal ignoring order")
}

func TestEqualArraysIgnoringOrder_withDifferentDuplicates(t *testing.T) {
	inputA := []int{1, 2, 2, 3}
	inputB := []int{2, 1, 3, 3}

	assert.False(t, EqualArraysIgnoringOrder(inputA, inputB), "Arrays with different duplicates should not be equal ignoring order")
}
