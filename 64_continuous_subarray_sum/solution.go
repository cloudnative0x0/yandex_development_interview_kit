package _64_continuous_subarray_sum

func checkSubarraySum(nums []int, k int) bool {
	remainderMap := make(map[int]int, len(nums))

	remainderMap[0] = -1

	runningSum := 0
	for i, num := range nums {
		runningSum += num
		remainder := runningSum % k

		if remainder < 0 {
			remainder += k
		}

		if prevIndex, exists := remainderMap[remainder]; exists {
			if i-prevIndex >= 2 {
				return true
			}
		} else {
			remainderMap[remainder] = i
		}
	}

	return false
}

//func main() {
//	nums := []int{23, 2, 4, 6, 7}
//	k := 6
//
//	fmt.Println(checkSubarraySum(nums, k)) // true: 2 + 4 = 6
//}
