package arrays

func FindMaxConsecutiveOnes(nums []int) int {
	current :=0
	maxCount :=0
	for _, num := range nums {
        if num == 1 {
            current++
            if current > maxCount {
                maxCount = current
            }
        } else {
            current = 0
        }
    }
	return maxCount
}