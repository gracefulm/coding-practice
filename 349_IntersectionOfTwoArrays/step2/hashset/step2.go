package step2

func intersection(nums1 []int, nums2 []int) []int {
	seen := make(map[int]struct{}, len(nums1))
	for _, num := range nums1 {
		seen[num] = struct{}{}
	}

	common := make([]int, 0, len(seen))
	for _, num := range nums2 {
		if _, ok := seen[num]; ok {
			common = append(common, num)
			delete(seen, num) // nums2 に同じ値が複数あっても 1 回だけ追加するため
		}
	}
	return common
}
