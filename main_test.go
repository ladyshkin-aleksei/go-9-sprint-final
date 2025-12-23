package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	size := 10
	result := generateRandomElements(size)

	if len(result) != size {
		t.Errorf("expected length %d, got %d", size, len(result))
	}
}

func TestMaximum(t *testing.T) {
	data := []int{1, 5, 3, 9, 2}
	expected := 9
	result := maximum(data)
	if result != expected {
		t.Errorf("expected %d, got %d", expected, result)
	}

	data = []int{42}
	expected = 42
	result = maximum(data)
	if result != expected {
		t.Errorf("expected %d, got %d", expected, result)
	}

	data = []int{}
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for empty slice")
		}
	}()
	maximum(data)
}
