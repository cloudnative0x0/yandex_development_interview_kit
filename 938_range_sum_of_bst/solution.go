package _938_range_sum_of_bst

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func rangeSumBST(root *TreeNode, low, high int) int {
	if root == nil {
		return 0
	}

	sum := 0

	if root.Val >= low && root.Val <= high {
		sum += root.Val
	}

	if root.Val > low {
		sum += rangeSumBST(root.Left, low, high)
	}

	if root.Val < high {
		sum += rangeSumBST(root.Right, low, high)
	}

	return sum
}

//func main() {
//	root := &TreeNode{
//		Val: 10,
//		Left: &TreeNode{
//			Val:   5,
//			Left:  &TreeNode{Val: 3},
//			Right: &TreeNode{Val: 7},
//		},
//		Right: &TreeNode{
//			Val:   15,
//			Right: &TreeNode{Val: 18},
//		},
//	}
//
//	fmt.Println(rangeSumBST(root, 7, 15)) // 7 + 10 + 15 = 32
//}
