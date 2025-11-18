package persistence

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd_WhenGivenNumbersValid_ShouldReturnSumOfNumbers(t *testing.T) {
	t.Run("TestAdd: should return the sum of two integers", func(t *testing.T) {
		actual := Add(2, 3)
		expected := 5

		assert.Equal(t, expected, actual, "they should be equal")
	})
}

func Add(x int, y int) int {
	return x + y
}
