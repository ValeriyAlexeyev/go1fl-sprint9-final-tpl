package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(10)
	if len(data) != 10 {
		t.Errorf("expected 10 elements, got %d", len(data))
	}

	data = generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("expected empty slice")
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", []int{}, 0},
		{"one element", []int{5}, 5},
		{"many elements", []int{1, 3, 2, 10, 4}, 10},
		{"all equal", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 5, 3, 9, 2, 8, 7, 4}

	got := maxChunks(data)
	want := 9

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}

	// крайние случаи
	if maxChunks([]int{}) != 0 {
		t.Errorf("expected 0 for empty slice")
	}

	if maxChunks([]int{42}) != 42 {
		t.Errorf("expected 42")
	}
}
