package arrays

import "testing"

func TestFindMaxConsecutiveOnes(t *testing.T){
	tests := []struct {
        input  []int
        output int
    }{
        {[]int{1,1,0,1,1,1}, 3},
        {[]int{1,0,1,1,0,1}, 2},
    }

    for _, tt := range tests {
        result := FindMaxConsecutiveOnes(tt.input)

        
            if result != tt.output {
                t.Errorf("expected %v, got %v", tt.output, result)
                break
            }
        
    }
}