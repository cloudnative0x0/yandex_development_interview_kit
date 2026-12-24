package main

func sortedSquares(nums []int) []int {
	left, right := 0, len(nums)-1
	result := make([]int, len(nums))

	for i := len(nums) - 1; i >= 0; i-- {
		leftSquare := nums[left] * nums[left]
		rightSquare := nums[right] * nums[right]

		if leftSquare > rightSquare {
			result[i] = leftSquare
			left++
		} else {
			result[i] = rightSquare
			right--
		}
	}

	return result
}

//func main() {
//	nums := []int{1, 2, -4, -2, 14, 18, 19}
//	fmt.Println(sortedSquares(nums))
//}
