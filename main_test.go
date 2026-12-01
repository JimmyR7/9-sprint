package main

import "testing"

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{name: "negative", size: -1, want: 0},
		{name: "zero", size: 0, want: 0},
		{name: "one", size: 1, want: 1},
		{name: "many", size: 100, want: 100},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := generateRandomElements(test.size)
			if len(data) != test.want {
				t.Fatalf("length = %d, want %d", len(data), test.want)
			}
			for i, value := range data {
				if value < 1 || value > test.size {
					t.Errorf("data[%d] = %d, want a value in [1, %d]", i, value, test.size)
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
		{name: "nil", want: 0},
		{name: "empty", data: []int{}, want: 0},
		{name: "single", data: []int{7}, want: 7},
		{name: "maximum first", data: []int{9, 3, 5}, want: 9},
		{name: "repeated maximum", data: []int{1, 8, 8, 2}, want: 8},
		{name: "negative", data: []int{-5, -2, -3}, want: -2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maximum(test.data); got != test.want {
				t.Errorf("maximum(%v) = %d, want %d", test.data, got, test.want)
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
		{name: "empty", want: 0},
		{name: "fewer elements than chunks", data: []int{-4, -1}, want: -1},
		{name: "equal chunks", data: []int{1, 2, 3, 4, 9, 6, 7, 8}, want: 9},
		{name: "maximum in remainder", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 12}, want: 12},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maxChunks(test.data); got != test.want {
				t.Errorf("maxChunks(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}
