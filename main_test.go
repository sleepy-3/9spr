package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name   string
		size   int
		result int
	}{
		{name: "size is nil", size: 0, result: 0},
		{name: "size is one", size: 1, result: 1},
		{name: "size is negetive", size: -10, result: 0},
		{name: "size is normal", size: 333, result: 333},
	}

	for _, test := range tests {
		testSlice := generateRandomElements(test.size)
		assert.Equal(t, test.result, len(testSlice))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		data   []int
		result int
	}{
		{data: nil, result: 0},
		{data: []int{}, result: 0},
		{data: []int{33}, result: 33},
		{data: []int{22, 55}, result: 55},
		{data: []int{5, 4236, 2, 87, 4, 42, 3, 4}, result: 4236},
		{data: []int{1, 6, 22, 62, 722, 623, 235, 1, 623, 5123, 1515, 7}, result: 5123},
	}

	for _, test := range tests {
		testMax := maximum(test.data)
		assert.Equal(t, test.result, testMax)
	}
}
