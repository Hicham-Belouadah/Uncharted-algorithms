package main


// @leet start
func groupAnagrams(strs []string) [][]string {
	// Space: O(n) -> cause the groups map can take up to n (number of
	// strings in strs) if no string is an anagram of another.
	groups := make(map[[26]int][]string, len(strs))

	// Time: O(n) -> n being the number of total chars in all the strings
	// in strs, cause you need to iterate over each char once.
	for _, s := range strs {
		var signature [26]int

		for i := 0; i < len(s); i++ {
			signature[s[i] - 'a']++
		}

		groups[signature] = append(groups[signature], s)
	}

	var result [][]string
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}
// @leet end
