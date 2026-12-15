package step1

func intersection(nums1 []int, nums2 []int) []int {
	uniques1 := make(map[int]struct{}, len(nums1))
	for _, num := range nums1 {
		uniques1[num] = struct{}{}
	}

	uniques2 := make(map[int]struct{}, len(nums2))
	for _, num := range nums2 {
		uniques2[num] = struct{}{}
	}

	intersection := make([]int, 0, len(uniques2))
	for num := range uniques2 {
		if _, ok := uniques1[num]; ok {
			intersection = append(intersection, num)
		}
	}
	return intersection
}
