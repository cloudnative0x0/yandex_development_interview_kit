package _238_product_of_array_except_self

func productExceptSelf(nums []int) []int {
	res := make([]int, len(nums))

	prefix := 1
	for i, num := range nums {
		res[i] = prefix
		prefix *= num
	}

	suffix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}

	return res
}

//func main() {
//	fmt.Println(productExceptSelf([]int{1, 2, 3, 4})) // [24 12 8 6]
//}
