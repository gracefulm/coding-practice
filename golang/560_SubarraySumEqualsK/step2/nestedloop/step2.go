package nestedloop

func subarraySum(nums []int, k int) int {
	numSubarrays := 0
	for i := range nums {
		sum := 0
		for _, num := range nums[i:] {
			sum += num
			if sum == k {
				numSubarrays++
			}
		}
	}
	return numSubarrays
}
