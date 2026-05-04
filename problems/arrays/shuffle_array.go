// Problem: Shuffle the Array
// Difficulty: Easy
// Topic: Arrays
// Link: https://leetcode.com/problems/concatenation-of-array/

package arrays

func Shuffle(nums []int, n int) []int {
	ans := make([]int, 2*n)
	for i := 0; i < n; i++ {
		ans[2*i] = nums[i]
		ans[2*i+1] = nums[i+n]
	}
	return ans
}
