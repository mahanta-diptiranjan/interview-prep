// Problem: Concatenation of Array
// Difficulty: Easy
// Topic: Arrays
// Link: https://leetcode.com/problems/concatenation-of-array/

package arrays

func GetConcatenation(nums []int) []int {
    n := len(nums)
    ans := make([]int, 2*n)

    // for i := 0; i < n; i++ {
    //     ans[i] = nums[i]
    //     ans[i+n] = nums[i]
    // }

    copy(ans, nums)
    copy(ans[n:], nums)

    return ans
}