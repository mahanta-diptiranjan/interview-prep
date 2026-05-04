package arrays

import "testing"

func TestGetConcatenation(t *testing.T) {
    tests := []struct {
        input  []int
        output []int
    }{
        {[]int{1, 2, 1}, []int{1, 2, 1, 1, 2, 1}},
        {[]int{1, 3, 2, 1}, []int{1, 3, 2, 1, 1, 3, 2, 1}},
    }

    for _, tt := range tests {
        result := GetConcatenation(tt.input)

        for i := range result {
            if result[i] != tt.output[i] {
                t.Errorf("expected %v, got %v", tt.output, result)
                break
            }
        }
    }
}