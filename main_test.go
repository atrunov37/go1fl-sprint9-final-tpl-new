package main

import (
	"testing"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	t.Run("negative size", func(t *testing.T) {
		got, err := generateRandomElements(-1)
		if err == nil {
			t.Fatal("expected error for negative size, got nil")
		}
		if got != nil {
			t.Fatalf("expected nil slice, got len=%d", len(got))
		}
	})

	t.Run("zero size", func(t *testing.T) {
		got, err := generateRandomElements(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected empty slice, got len=%d", len(got))
		}
	})

	t.Run("positive size", func(t *testing.T) {
		const size = 1000
		const upper = 999999999999

		got, err := generateRandomElements(size)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(got) != size {
			t.Fatalf("len(got)=%d, want %d", len(got), size)
		}

		for i, v := range got {
			if v < 0 || v >= upper {
				t.Fatalf("got[%d]=%d out of range [0, %d)", i, v, upper)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name    string
		data    []int
		want    int
		wantErr bool
	}{
		{
			name:    "empty slice",
			data:    nil,
			wantErr: true,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "positive values",
			data: []int{1, 9, 3, 7},
			want: 9,
		},
		{
			name: "negative values",
			data: []int{-5, -2, -10},
			want: -2,
		},
		{
			name: "mixed values",
			data: []int{-3, 0, 5, -1},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := maximum(tt.data)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("maximum(%v)=%d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	t.Run("positive values, length divisible by CHUNKS", func(t *testing.T) {
		data := make([]int, CHUNKS*2)
		for i := range data {
			data[i] = i
		}
		data[CHUNKS] = 10_000

		got, err := maxChunks(data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		const want = 10_000
		if got != want {
			t.Fatalf("maxChunks()=%d, want %d", got, want)
		}
	})

	t.Run("positive values, max in remainder", func(t *testing.T) {
		data := make([]int, CHUNKS*2+1)
		for i := range data {
			data[i] = i
		}
		data[len(data)-1] = 1_000_000

		got, err := maxChunks(data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		const want = 1_000_000
		if got != want {
			t.Fatalf("maxChunks()=%d, want %d", got, want)
		}
	})

	t.Run("all negative values", func(t *testing.T) {
		data := make([]int, CHUNKS*2)
		for i := range data {
			data[i] = -len(data) + i
		}

		got, err := maxChunks(data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		const want = -1
		if got != want {
			t.Fatalf("maxChunks()=%d, want %d", got, want)
		}
	})
}
