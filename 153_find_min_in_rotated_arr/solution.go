package _153_find_min_in_rotated_arr

func findMin(nums []int) int {
	left, right := 0, len(nums)-1

	for left < right {
		mid := left + (right-left)/2

		if nums[mid] > nums[right] {
			left = mid + 1
		} else {
			right = mid
		}
	}

	return nums[left]
}

//func main() {
//	fmt.Println(findMin([]int{4, 5, 6, 7, 0, 1, 2})) // 0
//}
