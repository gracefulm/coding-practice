package step1

func subarraySum(nums []int, k int) int {
	if len(nums) == 0 {
		return 0
	}
	sums := make([]int, 0, len(nums))
	result := 0
	for _, num := range nums {
		for i := range sums {
			sums[i] += num
		}
		sums = append(sums, num)
		for _, sum := range sums {
			if sum == k {
				result++
			}
		}
	}
	return result
}
