package _88_merge_sorted_array

func merge(nums1 []int, m int, nums2 []int, n int) {
	last1 := m - 1
	last2 := n - 1

	for i := len(nums1) - 1; i >= 0; i-- {
		if last2 < 0 {
			break
		}

		if last1 >= 0 && nums1[last1] > nums2[last2] {
			nums1[i] = nums1[last1]
			last1--
		} else {
			nums1[i] = nums2[last2]
			last2--
		}
	}
}

//func main() {
//	nums1 := []int{1, 2, 3, 0, 0, 0}
//	nums2 := []int{2, 5, 6}
//	m, n := 3, 3
//
//	merge(nums1, m, nums2, n)
//
//	fmt.Println(nums1)
//}
