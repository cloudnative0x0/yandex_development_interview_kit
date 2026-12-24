package _26_remove_dublicates

func removeDublicates(nums []int) int {
	if len(nums) <= 1 {
		return nums[0]
	}

	slow := 0

	for fast := 1; fast < len(nums); fast++ {
		if nums[slow] != nums[fast] {
			slow++
			nums[slow] = nums[fast]
		}
	}

	return slow + 1
}

//func main() {
//	nums := []int{1, 2, 3, 4, 4, 5, 14, 19}
//	fmt.Println(removeDublicates(nums))
//}
