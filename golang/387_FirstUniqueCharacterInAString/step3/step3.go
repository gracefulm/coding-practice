package step3

// 制約: s は英小文字のみ
func firstUniqChar(s string) int {
	var counts [26]int
	for _, r := range s {
		counts[r-'a']++
	}
	for i, r := range s {
		if counts[r-'a'] == 1 {
			return i
		}
	}
	return -1
}
