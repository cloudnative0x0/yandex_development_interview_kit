package _228_summary_ranges

import (
	"strconv"
)

func summaryRanges(nums []int) []string {
	result := make([]string, 0, len(nums))

	for i := 0; i < len(nums); i++ {
		start := nums[i]

		for i+1 < len(nums) && nums[i+1]-nums[i] == 1 {
			i++
		}

		if start == nums[i] {
			result = append(result, strconv.Itoa(start))
		} else {
			result = append(result, strconv.Itoa(start)+"->"+strconv.Itoa(nums[i]))
		}
	}

	return result
}

//func main() {
//	nums := []int{0, 1, 2, 4, 5, 7}
//	fmt.Println(summaryRanges(nums))
//}
