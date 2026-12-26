package _1493_longest_subarray_of_1s_after_deleting_an_element

func longestSubarray(nums []int) int {
	prev, curr, res := 0, 0, 0
	hasZero := false

	for _, num := range nums {
		if num == 1 {
			curr++
		} else {
			prev = curr
			curr = 0
			hasZero = true
		}

		res = max(res, prev+curr)
	}

	if hasZero {
		return res
	}

	return len(nums) - 1
}

//func main() {
//	nums := []int{1, 1, 0, 1}
//	fmt.Println(longestSubarray(nums))
//}
