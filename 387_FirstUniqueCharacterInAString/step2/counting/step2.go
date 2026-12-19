package step2

// 制約: s は英小文字のみ
func firstUniqChar(s string) int {
	var counts [26]int
	for i := 0; i < len(s); i++ {
		counts[s[i]-'a']++
	}

	for i := 0; i < len(s); i++ {
		if counts[s[i]-'a'] == 1 {
			return i
		}
	}
	return -1
}
