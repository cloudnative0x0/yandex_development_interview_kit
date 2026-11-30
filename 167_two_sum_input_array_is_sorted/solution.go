package _167_two_sum_input_array_is_sorted

// O(n), O(n)
func twoSum(numbers []int, target int) []int {
	values := make(map[int]int, 0)

	for i, v := range numbers {
		diff := target - v

		if val, ok := values[diff]; ok {
			return []int{val + 1, i + 1}
		}

		values[v] = i
	}

	return []int{}
}

//func twoSumTwoPointers(numbers []int, target int) []int {
//	left, right := 0, len(numbers)-1
//
//	for left < right {
//		sum := numbers[left] + numbers[right]
//
//		if sum == target {
//			return []int{left + 1, right + 1}
//		} else if sum < target {
//			left++
//		} else {
//			right--
//		}
//	}
//
//	return []int{}
//}

//func main() {
//	fmt.Println(twoSum([]int{1, 2, 3, 4, 5}, 7))
//}
