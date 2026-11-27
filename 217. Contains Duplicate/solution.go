package main


func containsDuplicate(nums []int) bool {
  // Space: O(n) -> cause seen can grow as big as nums if no duplicates exist
	seen := make(map[int]struct{})

  // Time: O(n) -> cause loop can iterate over all the elements of nums if no duplicates exist
	for _, n := range nums {
		if _, ok := seen[n]; ok {
			return true
		}
		seen[n] = struct{}{}
	}

	return false
}
// @leet end
