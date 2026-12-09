package main

// @leet start
func removeElement(nums []int, val int) int {
	// It's a two pointers/in place array filtering problem. 
	// specificly I believe this is the same-direction variant
	// here k is gonna act as the wirte pointer and the loop over the nums 
	// would act like the second read pointer

	k := 0
	for i, n := range nums {
		if n != val {
			tmp := nums[k]
			nums[k] = n
      nums[i] = tmp
			k++
		}
	}

	expectedNums := nums[:k]
	return len(expectedNums)
}
// @leet end
