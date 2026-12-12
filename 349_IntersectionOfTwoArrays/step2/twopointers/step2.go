package step2

import "slices"

// 注意: nums1, nums2 をその場でソートするため、呼び出し元のスライスが書き換わる
func intersection(nums1 []int, nums2 []int) []int {
	slices.Sort(nums1)
	slices.Sort(nums2)

	var result []int
	i, j := 0, 0
	for i < len(nums1) && j < len(nums2) {
		switch {
		case nums1[i] < nums2[j]:
			i++
		case nums1[i] > nums2[j]:
			j++
		default:
			// ソート済みなので、同じ値は result の末尾にしか現れない
			if len(result) == 0 || result[len(result)-1] != nums1[i] {
				result = append(result, nums1[i])
			}
			i++
			j++
		}
	}
	return result
}
