package _560_subarray_sum_equals_kg

func subarraySum(nums []int, k int) int {
	count := 0
	sum := 0
	prefix := map[int]int{0: 1}

	for _, num := range nums {
		sum += num
		count += prefix[sum-k]
		prefix[sum]++
	}

	return count
}

//func main() {
//	nums := []int{1, 1, 1}
//	k := 2
//	fmt.Println(subarraySum(nums, k))
//}
