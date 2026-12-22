package prefixsum

func subarraySum(nums []int, k int) int {
	prefixSumToCount := make(map[int]int, len(nums))
	// 要素を1つも足していない時点の累積和0を登録しておく。
	// これがないと、先頭から始まる部分配列を数え漏らす。
	prefixSumToCount[0] = 1

	prefixSum, numSubarrays := 0, 0
	for _, num := range nums {
		prefixSum += num
		numSubarrays += prefixSumToCount[prefixSum-k]
		prefixSumToCount[prefixSum]++
	}
	return numSubarrays
}
