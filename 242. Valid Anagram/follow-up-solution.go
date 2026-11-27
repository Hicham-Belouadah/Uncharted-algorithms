package main

import "unicode/utf8"

// @leet start
func isAnagram(s string, t string) bool {
	if utf8.RuneCountInString(s) != utf8.RuneCountInString(t) {
		return false
	}

	// Space: O(k) -> Where k is the number of distinct runes 
	// which is alwasy less than n, the length of s or t.
	count := make(map[rune]int)

	// Time: O(n) -> cause the loop go as many times as the length of 
	// the strings s and t
	for _, r := range s {
		count[r]++
	}

	// Time: O(n) -> cause the loop go as many times as the length of 
	// the strings s and t
	for _, r := range t {
		count[r]--
	}

	for _, c := range count {
		if c != 0 {
			return false
		}
	}	

	return true
}
// @leet end
