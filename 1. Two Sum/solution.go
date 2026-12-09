package main


// @leet start
func twoSum(nums []int, target int) []int {
	// Space: O(n) -> cause potentionaly the "seen" map can 
	// go thro n-1 (all the elements but the last one) before 
	// finding the right couple.
	seen := make(map[int]int, len(nums))

	// Time: O(n) -> cause it can penetionly go thro n (all the numbers
	// in nums) before it can find the right couple.
	for i, n := range nums {
		compliment := target - n

		if j, ok := seen[compliment]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}

	// the problem specifies that a solution must exist so this 
	// line would never be reached, but it's needed to satisfy
	// the compiler.
	return nil
}
// @leet end
