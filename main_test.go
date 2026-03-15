package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"zero size", 0},
		{"positive size", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.size {
				t.Errorf("expected length %d, got %d", tt.size, len(got))
			}
			for i, v := range got {
				if v <= 0 {
					t.Errorf("element at index %d is not positive: %d", i, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"all equal", []int{7, 7, 7}, 7},
		{"negative numbers? (not expected, but still)", []int{-1, -5, -3}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2, 8, 4, 7, 6}, 9},
		{"all equal", []int{7, 7, 7, 7, 7, 7, 7, 7}, 7},
		{"less than CHUNKS elements", []int{1, 2, 3}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}
