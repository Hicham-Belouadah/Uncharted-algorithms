package main


// @leet start
func getConcatenation(nums []int) []int {
	// Space: O(n) -> cause it's 2*O(n) n being number of elements
	// in nums. thus its O(n)
	result := make([]int, len(nums)*2)
	// Time: O(n) -> iterarting over each element of nums once
	for i, val := range nums {
		ii := i + len(nums)
		result[i], result[ii] = val, val
	}
	return result
}
// @leet end
