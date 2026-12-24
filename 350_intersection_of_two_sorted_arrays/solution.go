package main

func intersect(nums1 []int, nums2 []int) []int {
	freq := make(map[int]int, 0)
	result := make([]int, 0)

	for _, num := range nums1 {
		freq[num]++
	}

	for _, num := range nums2 {
		if freq[num] > 0 {
			result = append(result, num)
			freq[num]--
		}
	}

	return result
}

//func main() {
//	nums1 := []int{1, 2, 2, 1}
//	nums2 := []int{2, 2}
//
//	fmt.Println(intersect(nums1, nums2))
//}
//
