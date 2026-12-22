package step3

import "slices"

func groupAnagrams(strs []string) [][]string {
	sortedStrToIndex := make(map[string]int, len(strs))
	groups := make([][]string, 0, len(strs))
	for _, str := range strs {
		sortedStr := sortString(str)
		if i, ok := sortedStrToIndex[sortedStr]; ok {
			groups[i] = append(groups[i], str)
			continue
		}
		groups = append(groups, []string{str})
		sortedStrToIndex[sortedStr] = len(groups) - 1
	}
	return groups
}

func sortString(s string) string {
	bs := []byte(s)
	slices.Sort(bs)
	return string(bs)
}
