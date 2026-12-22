package step2

// 制約: s は英小文字のみ
func firstUniqChar(s string) int {
	const (
		notSeen  = -1
		repeated = -2
	)

	// 1回だけ出てきた文字は最初の位置、それ以外は notSeen / repeated を持つ
	var firstIndex [26]int
	for i := range firstIndex {
		firstIndex[i] = notSeen
	}
	for i := 0; i < len(s); i++ {
		c := s[i] - 'a'
		if firstIndex[c] == notSeen {
			firstIndex[c] = i
		} else {
			firstIndex[c] = repeated
		}
	}

	// 2回目のループは s ではなく 26 文字分だけで済む
	result := -1
	for _, index := range firstIndex {
		if index >= 0 && (result == -1 || index < result) {
			result = index
		}
	}
	return result
}
