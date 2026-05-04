package arrays

import "testing"

func TestShuffle(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		n      int
		expect []int
	}{
		{
			name:   "example 1",
			nums:   []int{2, 5, 1, 3, 4, 7},
			n:      3,
			expect: []int{2, 3, 5, 4, 1, 7},
		},
		{
			name:   "example 2",
			nums:   []int{1, 2, 3, 4, 4, 3, 2, 1},
			n:      4,
			expect: []int{1, 4, 2, 3, 3, 2, 4, 1},
		},
		{
			name:   "example 3",
			nums:   []int{1, 1, 2, 2},
			n:      2,
			expect: []int{1, 2, 1, 2},
		},
		{
			name:   "minimum size",
			nums:   []int{10, 20},
			n:      1,
			expect: []int{10, 20},
		},
		{
			name:   "all same values",
			nums:   []int{5, 5, 5, 5, 5, 5},
			n:      3,
			expect: []int{5, 5, 5, 5, 5, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Shuffle(tt.nums, tt.n)

			if len(result) != len(tt.expect) {
				t.Fatalf("length mismatch: got %d, want %d", len(result), len(tt.expect))
			}

			for i := range result {
				if result[i] != tt.expect[i] {
					t.Errorf("mismatch at index %d: got %d, want %d", i, result[i], tt.expect[i])
				}
			}
		})
	}
}