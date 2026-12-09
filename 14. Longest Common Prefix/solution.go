package main


// @leet start
func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	prefix := []rune(strs[0])
	
	for _, s := range strs[1:] {
		other := []rune(s)

		n := 0
		for n < len(prefix) && n < len(other) && prefix[n] == other[n] {
			n++
		}

		prefix = prefix[:n]
		if len(prefix) == 0 {
			return ""
		}
	}

	return string(prefix)
}
// @leet end
