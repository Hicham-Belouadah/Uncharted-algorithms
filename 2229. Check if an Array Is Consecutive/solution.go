package main

func isConsecutive(nums []int) bool {
	lo, hi := nums[0], nums[0]

	// Time: 2O(n) so: O(n)
	// first O(n) loop
	for _, n := range nums {
		if n < lo {
			lo = n
		}

		if n > hi {
			hi = n
		}
	}

	n := len(nums)

	if hi - lo != n - 1 {
		return false
	}

	// Space: O(n) -> cause seen length depend on the size of nums (n)
	seen := make([]bool, n)

	// second O(n) loop
	for _, n := range nums {
		if seen[n-lo] {
			return false
		}
		seen[n-lo] = true
	}

	return true
}
