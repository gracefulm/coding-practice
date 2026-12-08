package step4

import (
	"maps"
	"slices"
)

func groupAnagrams(strs []string) [][]string {
	sortedStrToGroup := make(map[string][]string, len(strs))
	for _, str := range strs {
		sortedStr := sortString(str)
		sortedStrToGroup[sortedStr] = append(sortedStrToGroup[sortedStr], str)
	}

	return slices.Collect(maps.Values(sortedStrToGroup))
}

func sortString(s string) string {
	bs := []byte(s)
	slices.Sort(bs)
	return string(bs)
}
