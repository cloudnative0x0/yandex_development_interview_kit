package _283_move_zeroes

func moveZeroes(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}

	j := 0

	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			continue
		}

		if nums[i] != 0 {
			nums[j], nums[i] = nums[i], nums[j]
			j++
		}
	}

	return nums
}

//func main() {
//	fmt.Println(moveZeroes([]int{1, 2, 0, 5, 0, 7}))
//}
