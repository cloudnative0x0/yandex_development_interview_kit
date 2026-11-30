package _1_two_sum

func twoSum(nums []int, target int) []int {
	if len(nums) <= 1 {
		return []int{}
	}

	values := make(map[int]int, 0)

	for i, v := range nums {
		diff := target - v

		if val, ok := values[diff]; ok {
			return []int{val, i}
		}

		values[v] = i
	}

	return []int{}
}

//func main() {
//	fmt.Println(twoSum([]int{1, 2, 3, 4, 5}, 7))
//}
