package main


// @leet start
func topKFrequent(nums []int, k int) []int {
	// Space: O(N) -> N being the number of distinct counts in nums that 
	// can reach n if every element is distinct
	counts := make(map[int]int)
	// Time: O(n) -> iterating over all the elements in nums, n  being
	// the number of elements in nums
	for _, n := range nums {
		counts[n]++
	}

	// Space: 2*O(N) thus it is still O(N)
	buckets := make([][]int, len(nums)+1)
	// Time: O(N) thus the time is still at O(n) N is always less or
	// equal to n
	for val, c := range counts {
		buckets[c] = append(buckets[c], val)
	}

	// Space: O(1) -> cause it is a fixed factors k thus it is still O(N)
	result := make([]int, 0, k)
	// Time: O(1) -> cause it's looping k times, a fixed factor. thus 
	// it's still at O(n)
	for i := len(buckets)-1; i >= 1 && len(result) < k; i-- {
		for _, val := range buckets[i] {
			result = append(result, val)
			if len(result) == k {
				break                      
			}
		}
	}
	return result
}
// @leet end
