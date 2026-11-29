package main


// Time: O(n)
// Space: O(n)
func isConsecutiveArray(nums []int) bool {
	lo, hi := nums[0], nums[0]
	// Time: O(n)
	for _, num := range nums {
		if num < lo {
			lo = num
		}
		if num > hi {
			hi = num
		}
	}

	n := len(nums)
  if hi - lo != n - 1 {
		return false
	}

	// Space: O(n)
	seen := make([]bool, n)
	// Time: O(n)
	for _, num := range nums {
		if seen[num - lo] {
			return false
		}
		seen[num - lo] = true
	}
	return true
}


// Time: O(n)
// Space: O(k)
func isConsecutiveMap(nums []int) bool {
	lo, hi := nums[0], nums[0]
	n := len(nums)

	// Space: O(k) -> k < n -- k = distinc elements in nums
	seen := make(map[int]struct{})

	// Time: O(n)
	for _, num := range nums {
		if _, ok := seen[num]; ok {
			return false
		}
		seen[num] = struct{}{}

		if num < lo {
			lo = num
		}
		if num > hi {
			hi = num
		}
	}

	if hi-lo != n-1 {
		return false
	}
	return true
}
