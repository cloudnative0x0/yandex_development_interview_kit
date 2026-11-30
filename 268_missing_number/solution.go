package _268_missing_number

func missingNumber(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	res := 0

	for i := 0; i < len(nums); i++ {
		res ^= i
		res ^= nums[i]
	}

	res ^= len(nums)

	return res
}

//func main() {
//	fmt.Println(missingNumber([]int{0, 1, 2, 4}))
//}
