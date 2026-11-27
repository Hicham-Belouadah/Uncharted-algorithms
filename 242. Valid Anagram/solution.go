package main


// @leet start
func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	// Space: O(1) -> cause We're doing a frequency-check with a
	// fixed-sized count array.
	var count [26]int

	// Time: O(n) -> cause the loop go as many times as the length of 
	// the strings s and t
	for i := 0; i < len(s); i++ {
		count[s[i] - 'a']++
		count[t[i] - 'a']--
	}

	for _, c := range count {
		if c != 0 {
			return false
		}
	}	

	return true
}
// @leet end
