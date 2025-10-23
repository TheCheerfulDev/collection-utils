package collections

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSet_Add_Equals_Size(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setA.Add(3)
	setB := NewSet[int]()
	setB.Add(1)
	setB.Add(2)
	setB.Add(3)

	assert.True(t, setA.Equals(setB), "Sets should be equal after adding the same elements")
	assert.True(t, setB.Equals(setA), "Sets should be equal after adding the same elements")
	assert.Equal(t, 3, setA.Size(), "Set size should be 3 after adding 3 unique elements")
}

func TestSet_Remove_Contains(t *testing.T) {
	set := NewSet[string]()
	set.Add("a")
	set.Add("b")
	set.Add("c")

	assert.True(t, set.Contains("b"), "Set should contain 'b' before removal")
	set.Remove("b")
	assert.False(t, set.Contains("b"), "Set should not contain 'b' after removal")
}

func TestSet_Equals_DifferentOrders(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setA.Add(3)
	setB := NewSet[int]()
	setB.Add(3)
	setB.Add(2)
	setB.Add(1)

	assert.True(t, setA.Equals(setB), "Sets should be equal regardless of the order of elements")
}

func TestSet_Equals_DifferentSizes(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setB := NewSet[int]()
	setB.Add(1)
	setB.Add(2)
	setB.Add(3)

	assert.False(t, setA.Equals(setB), "Sets with different sizes should not be equal")
}

func TestSet_Equals_DifferentElements(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setB := NewSet[int]()
	setB.Add(1)
	setB.Add(3)

	assert.False(t, setA.Equals(setB), "Sets with different elements should not be equal")
}

func TestSet_EmptySetsEqual(t *testing.T) {
	setA := NewSet[int]()
	setB := NewSet[int]()

	assert.True(t, setA.Equals(setB), "Two empty sets should be equal")
}

func TestSet_Add_DuplicateElements(t *testing.T) {
	set := NewSet[int]()
	set.Add(1)
	set.Add(1)
	set.Add(1)

	assert.Equal(t, 1, set.Size(), "Set size should be 1 after adding duplicate elements")
}

func TestSet_List(t *testing.T) {
	set := NewSet[int]()
	set.Add(1)
	set.Add(2)
	set.Add(3)

	list := set.List()
	expected := []int{1, 2, 3}

	assert.ElementsMatch(t, expected, list, "List should contain all elements in the set")
}

func TestGenericEquals(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setB := NewSet[int]()
	setB.Add(1)
	setB.Add(2)

	assert.True(t, Equals[int](setA, setB), "Generic Equals function should confirm sets are equal")
}

func TestGenericEquals_DifferentSets(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setB := NewSet[int]()
	setB.Add(1)
	setB.Add(3)

	assert.False(t, Equals[int](setA, setB), "Generic Equals function should confirm sets are not equal")
}
