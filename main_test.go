package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name   string
		size   int
		expect func([]int) bool
	}{
		{"zero size", 0, func(data []int) bool { return len(data) == 0 }},
		{"small size", 5, func(data []int) bool { return len(data) == 5 }},
		{"large size", 1000, func(data []int) bool { return len(data) == 1000 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			require.True(t, tt.expect(result), "generateRandomElements(%d) failed", tt.size)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0}, // Обработайте этот случай в вашей функции maximum соответствующим образом
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"all equal", []int{5, 5, 5}, 5},
		{"negative numbers", []int{-1, -5, -3, -9, -2}, -1},
		{"mixed numbers", []int{-5, 0, 5, -10, 10}, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			require.Equal(t, tt.want, got, "maximum(%v) = %d", tt.data, got)
		})
	}
}
