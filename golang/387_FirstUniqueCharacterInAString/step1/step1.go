package step1

func firstUniqChar(s string) int {
	letterToCount := make(map[byte]int, len(s))
	charBytes := []byte(s)
	for _, b := range charBytes {
		letterToCount[b]++
	}

	for i, b := range charBytes {
		if c, ok := letterToCount[b]; ok && c == 1 {
			return i
		}
	}
	return -1
}
