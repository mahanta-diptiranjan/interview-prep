package main

import (
    "fmt"
    "interview-prep/problems/arrays"
)

func main() {
    // nums := []int{1, 2, 1}
    // fmt.Println(arrays.GetConcatenation(nums))

	// nums := []int{2,5,1,3,4,7}
	// fmt.Println(arrays.Shuffle(nums,3))

    nums := []int{1,0,1,1,1,0,1}
    fmt.Println(arrays.FindMaxConsecutiveOnes(nums))

}